package helpers

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

const testUUID = "0b0f5a4e-6c1f-4f0e-9a55-3a1f0f0c9d21"

func TestFileIDMustBePlainUUID(t *testing.T) {
	t.Chdir(t.TempDir())
	files := []string{
		"tmp/" + testUUID + ".png",
		"evidence/" + testUUID + ".png",
		"private/key.pem",
	}
	for _, f := range files {
		if err := os.MkdirAll(filepath.Dir(f), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(f, []byte(f), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	for _, id := range []string{
		"",
		"*",
		"????????-????-????-????-????????????",
		"[0-9]" + testUUID[1:],
		testUUID[:35] + "*",
		"../evidence/" + testUUID,
		"../evidence/*",
		"../private/key",
		testUUID + "/../../private/key",
		"urn:uuid:" + testUUID,
		"{" + testUUID + "}",
		"0b0f5a4e6c1f4f0e9a553a1f0f0c9d21",
		testUUID + ".png",
		" " + testUUID,
		"tmp/" + testUUID + ".png",
		"http://localhost:8080/storage/public/avatars/" + testUUID + ".png",
	} {
		_, metaErr := GetFileMetadata(id, "tmp")
		_, moveErr := MoveFile(id, "tmp", "out")
		_, copyErr := CopyFile(id, "tmp", "out")
		for name, err := range map[string]error{"GetFileMetadata": metaErr, "MoveFile": moveErr, "CopyFile": copyErr} {
			var custom *CustomError
			if !errors.As(err, &custom) {
				t.Errorf("%s(%q): want a CustomError (4xx), got %v", name, id, err)
			}
		}
	}

	for _, f := range files {
		if b, err := os.ReadFile(f); err != nil || string(b) != f {
			t.Errorf("%s was touched: %q %v", f, b, err)
		}
	}
	if _, err := os.Stat("out"); !os.IsNotExist(err) {
		t.Error("a refused ID still wrote to the destination folder")
	}
}

func TestUploadedFileMovesThereAndBack(t *testing.T) {
	t.Chdir(t.TempDir())
	src := "tmp/" + testUUID + ".JPG"
	if err := os.MkdirAll("tmp", 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(src, []byte("photo"), 0o644); err != nil {
		t.Fatal(err)
	}

	meta, err := GetFileMetadata(testUUID, "tmp")
	if err != nil || meta.Extension != ".jpg" || meta.SizeBytes != 5 || meta.FullPath != src {
		t.Fatalf("metadata: %+v %v", meta, err)
	}
	moved, err := MoveFile(testUUID, "tmp", "evidence")
	if err != nil || moved != "evidence/"+testUUID+".JPG" {
		t.Fatalf("move: %q %v", moved, err)
	}
	if _, err := os.Stat(src); !os.IsNotExist(err) {
		t.Error("source file is still there")
	}
	// The rollback after a failed check-in moves the same ID back.
	if _, err := MoveFile(testUUID, "evidence", "tmp"); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(src); string(b) != "photo" {
		t.Errorf("content after the round trip: %q", b)
	}
	if _, err := MoveFile("7c9e6679-7425-40de-944b-e07fc1f90ae7", "tmp", "evidence"); err == nil {
		t.Error("an unknown UUID must be an error")
	}
}
