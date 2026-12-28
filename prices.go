package main

import (
	"archive/zip"
	"bytes"
	"context"
	"database/sql"
	"encoding/csv"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"slices"
	"strings"

	"github.com/lib/pq"
)

type service struct{ db *sql.DB }
type summary struct {
	Items      int64       `json:"total_items"`
	Categories int         `json:"total_categories"`
	Price      json.Number `json:"total_price"`
}

var fields = []string{"id", "name", "category", "price", "create_date"}
var badCSV = errors.New("invalid CSV")

func (s service) insert(ctx context.Context, data []byte) (summary, error) {
	var stats summary
	reader := csv.NewReader(bytes.NewReader(bytes.TrimPrefix(data, []byte{0xef, 0xbb, 0xbf})))
	header, err := reader.Read()
	if err != nil || !slices.Equal(header, fields) {
		return stats, badCSV
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return stats, err
	}
	defer tx.Rollback()
	stmt, err := tx.PrepareContext(ctx, pq.CopyIn("prices", fields...))
	if err != nil {
		return stats, err
	}
	defer stmt.Close()
	for {
		row, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return stats, badCSV
		}
		if _, err = stmt.ExecContext(ctx, row[0], row[1], row[2], row[3], row[4]); err != nil {
			return stats, err
		}
		stats.Items++
	}
	if _, err = stmt.ExecContext(ctx); err != nil {
		return stats, err
	}
	if err = stmt.Close(); err != nil {
		return stats, err
	}
	var amount string
	err = tx.QueryRowContext(ctx, "SELECT COUNT(DISTINCT category),COALESCE(SUM(price),0)::text FROM prices").Scan(&stats.Categories, &amount)
	if err != nil {
		return stats, err
	}
	stats.Price = json.Number(amount)
	return stats, tx.Commit()
}

func (s service) upload(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxUpload+(1<<20))
	raw, err := payload(r)
	if err != nil {
		http.Error(w, "expected archive or multipart field file", 400)
		return
	}
	data, err := unpack(raw, r.URL.Query().Get("type"))
	if err != nil {
		http.Error(w, "expected ZIP or TAR containing one CSV", 400)
		return
	}
	stats, err := s.insert(r.Context(), data)
	if err != nil {
		var pg *pq.Error
		if errors.Is(err, badCSV) || (errors.As(err, &pg) && strings.HasPrefix(string(pg.Code), "22")) {
			http.Error(w, "invalid CSV", 400)
			return
		}
		log.Print(err)
		http.Error(w, "database error", 500)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	if err = json.NewEncoder(w).Encode(stats); err != nil {
		log.Print(err)
	}
}

func (s service) download(w http.ResponseWriter, r *http.Request) {
	rows, err := s.db.QueryContext(r.Context(), "SELECT id,name,category,price,to_char(create_date,'YYYY-MM-DD') FROM prices ORDER BY id,create_date,name,category,price")
	if err != nil {
		log.Print(err)
		http.Error(w, "database error", 500)
		return
	}
	defer rows.Close()
	w.Header().Set("Content-Type", "application/zip")
	w.Header().Set("Content-Disposition", `attachment; filename="prices.zip"`)
	if err = writePrices(w, rows); err != nil {
		log.Print(err)
	}
}

func writePrices(out io.Writer, rows *sql.Rows) error {
	z := zip.NewWriter(out)
	f, err := z.Create("data.csv")
	if err != nil {
		return err
	}
	c := csv.NewWriter(f)
	if err = c.Write(fields); err != nil {
		return err
	}
	for rows.Next() {
		var rec [5]string
		if err = rows.Scan(&rec[0], &rec[1], &rec[2], &rec[3], &rec[4]); err != nil {
			return err
		}
		if err = c.Write(rec[:]); err != nil {
			return err
		}
	}
	if err = rows.Err(); err != nil {
		return err
	}
	c.Flush()
	if err = c.Error(); err != nil {
		return err
	}
	return z.Close()
}
