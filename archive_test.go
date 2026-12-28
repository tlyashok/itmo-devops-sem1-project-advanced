package main

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"net/http/httptest"
	"os"
	"testing"
)

func TestSample(t *testing.T) {
	raw, err := os.ReadFile("sample_data.zip")
	if err != nil {
		t.Fatal(err)
	}
	want, err := os.ReadFile("sample_data/data.csv")
	if err != nil {
		t.Fatal(err)
	}
	for _, kind := range []string{"", "zip"} {
		got, err := unpack(raw, kind)
		if err != nil || !bytes.Equal(got, want) {
			t.Fatalf("zip %s: %v", kind, err)
		}
	}
	var buf bytes.Buffer
	tw := tar.NewWriter(&buf)
	if err := tw.WriteHeader(&tar.Header{Name: "test_data.csv", Size: int64(len(want)), Mode: 0600}); err != nil {
		t.Fatal(err)
	}
	if _, err := tw.Write(want); err != nil {
		t.Fatal(err)
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	got, err := unpack(buf.Bytes(), "tar")
	if err != nil || !bytes.Equal(got, want) {
		t.Fatalf("tar: %v", err)
	}
}

func TestAmbiguousZip(t *testing.T) {
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for _, n := range []string{"one.csv", "two.csv"} {
		w, err := zw.Create(n)
		if err != nil {
			t.Fatal(err)
		}
		if _, err = w.Write([]byte("row")); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := unpack(buf.Bytes(), "zip"); err == nil {
		t.Fatal("expected ambiguous archive error")
	}
}

func TestInvalidRequests(t *testing.T) {
	for _, kind := range []string{"zip", "tar", "rar"} {
		rr := httptest.NewRecorder()
		routes(nil).ServeHTTP(rr, httptest.NewRequest("POST", "/api/v0/prices?type="+kind, bytes.NewBufferString("bad")))
		if rr.Code != 400 {
			t.Fatalf("%s returned %d", kind, rr.Code)
		}
	}
}
