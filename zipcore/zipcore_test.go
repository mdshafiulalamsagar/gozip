package zipcore

import (
	"archive/zip"
	"os"
	"path/filepath"
	"testing"
)

// TestCreateZipFromPaths checks that a zip file is created
// and contains the expected number of files.
func TestCreateZipFromPaths(t *testing.T) {
	tmpDir := t.TempDir()

	fileA := filepath.Join(tmpDir, "a.txt")
	fileB := filepath.Join(tmpDir, "b.txt")
	if err := os.WriteFile(fileA, []byte("aaa"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(fileB, []byte("bbb"), 0644); err != nil {
		t.Fatal(err)
	}

	zipPath := filepath.Join(tmpDir, "out.zip")
	if err := CreateZipFromPaths(zipPath, []string{fileA, fileB}); err != nil {
		t.Fatalf("CreateZipFromPaths failed: %v", err)
	}

	r, err := zip.OpenReader(zipPath)
	if err != nil {
		t.Fatalf("cannot open zip: %v", err)
	}
	defer r.Close()

	if len(r.File) != 2 {
		t.Fatalf("expected 2 files in zip, got %d", len(r.File))
	}
}

// TestExtractZip checks that ExtractZip restores the original files
// with the same content that was zipped.
func TestExtractZip(t *testing.T) {
	tmpDir := t.TempDir()

	fileA := filepath.Join(tmpDir, "a.txt")
	fileB := filepath.Join(tmpDir, "b.txt")
	if err := os.WriteFile(fileA, []byte("alpha"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(fileB, []byte("beta"), 0644); err != nil {
		t.Fatal(err)
	}

	zipPath := filepath.Join(tmpDir, "out.zip")
	if err := CreateZipFromPaths(zipPath, []string{fileA, fileB}); err != nil {
		t.Fatalf("create failed: %v", err)
	}

	extractDir := filepath.Join(tmpDir, "extracted")
	if err := ExtractZip(zipPath, extractDir); err != nil {
		t.Fatalf("extract failed: %v", err)
	}

	gotA, err := os.ReadFile(filepath.Join(extractDir, "a.txt"))
	if err != nil {
		t.Fatalf("cannot read a.txt: %v", err)
	}
	if string(gotA) != "alpha" {
		t.Fatalf("a.txt content mismatch: got %q", gotA)
	}

	gotB, err := os.ReadFile(filepath.Join(extractDir, "b.txt"))
	if err != nil {
		t.Fatalf("cannot read b.txt: %v", err)
	}
	if string(gotB) != "beta" {
		t.Fatalf("b.txt content mismatch: got %q", gotB)
	}
}

// TestAdaptiveCompression checks that a .jpg file is stored without
// Deflate, while a .txt file is Deflated.
func TestAdaptiveCompression(t *testing.T) {
	tmpDir := t.TempDir()

	txtFile := filepath.Join(tmpDir, "note.txt")
	jpgFile := filepath.Join(tmpDir, "photo.jpg")
	if err := os.WriteFile(txtFile, []byte("some compressible text"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(jpgFile, []byte("pretend jpeg bytes"), 0644); err != nil {
		t.Fatal(err)
	}

	zipPath := filepath.Join(tmpDir, "out.zip")
	if err := CreateZipFromPaths(zipPath, []string{txtFile, jpgFile}); err != nil {
		t.Fatalf("create failed: %v", err)
	}

	r, err := zip.OpenReader(zipPath)
	if err != nil {
		t.Fatalf("cannot open zip: %v", err)
	}
	defer r.Close()

	methods := map[string]uint16{}
	for _, f := range r.File {
		methods[filepath.Base(f.Name)] = f.Method
	}

	if methods["note.txt"] != zip.Deflate {
		t.Errorf("note.txt should be Deflated, got method %d", methods["note.txt"])
	}
	if methods["photo.jpg"] != zip.Store {
		t.Errorf("photo.jpg should be Stored, got method %d", methods["photo.jpg"])
	}
}

// TestUpdateZipAddsNewFile checks that UpdateZip keeps existing
// entries and adds a new file.
func TestUpdateZipAddsNewFile(t *testing.T) {
	tmpDir := t.TempDir()

	// Create zip with one file.
	fileA := filepath.Join(tmpDir, "a.txt")
	if err := os.WriteFile(fileA, []byte("alpha"), 0644); err != nil {
		t.Fatal(err)
	}
	zipPath := filepath.Join(tmpDir, "out.zip")
	if err := CreateZipFromPaths(zipPath, []string{fileA}); err != nil {
		t.Fatalf("create failed: %v", err)
	}

	// Add a second file via update.
	fileB := filepath.Join(tmpDir, "b.txt")
	if err := os.WriteFile(fileB, []byte("beta"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := UpdateZip(zipPath, []string{fileB}); err != nil {
		t.Fatalf("update failed: %v", err)
	}

	// Zip should now have two files.
	r, err := zip.OpenReader(zipPath)
	if err != nil {
		t.Fatalf("cannot open: %v", err)
	}
	defer r.Close()

	if len(r.File) != 2 {
		t.Fatalf("expected 2 files, got %d", len(r.File))
	}

	found := map[string]bool{}
	for _, f := range r.File {
		found[f.Name] = true
	}
	if !found["a.txt"] || !found["b.txt"] {
		t.Fatalf("expected a.txt and b.txt, got %v", found)
	}
}

// TestUpdateZipReplacesFile checks that adding a file with the
// same name replaces the old content.
func TestUpdateZipReplacesFile(t *testing.T) {
	tmpDir := t.TempDir()

	fileA := filepath.Join(tmpDir, "a.txt")
	if err := os.WriteFile(fileA, []byte("old content"), 0644); err != nil {
		t.Fatal(err)
	}
	zipPath := filepath.Join(tmpDir, "out.zip")
	if err := CreateZipFromPaths(zipPath, []string{fileA}); err != nil {
		t.Fatalf("create failed: %v", err)
	}

	// Overwrite the same file with new content.
	if err := os.WriteFile(fileA, []byte("new content"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := UpdateZip(zipPath, []string{fileA}); err != nil {
		t.Fatalf("update failed: %v", err)
	}

	extractDir := filepath.Join(tmpDir, "extracted")
	if err := ExtractZip(zipPath, extractDir); err != nil {
		t.Fatalf("extract failed: %v", err)
	}

	got, err := os.ReadFile(filepath.Join(extractDir, "a.txt"))
	if err != nil {
		t.Fatalf("cannot read: %v", err)
	}
	if string(got) != "new content" {
		t.Fatalf("expected 'new content', got %q", got)
	}
}

// TestDeleteFromZipRemovesEntry checks that DeleteFromZip removes
// only the requested entry and keeps the rest.
func TestDeleteFromZipRemovesEntry(t *testing.T) {
	tmpDir := t.TempDir()

	// Create zip with two files.
	fileA := filepath.Join(tmpDir, "a.txt")
	fileB := filepath.Join(tmpDir, "b.txt")
	if err := os.WriteFile(fileA, []byte("alpha"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(fileB, []byte("beta"), 0644); err != nil {
		t.Fatal(err)
	}
	zipPath := filepath.Join(tmpDir, "out.zip")
	if err := CreateZipFromPaths(zipPath, []string{fileA, fileB}); err != nil {
		t.Fatalf("create failed: %v", err)
	}

	// Delete only a.txt.
	removed, err := DeleteFromZip(zipPath, []string{"a.txt"})
	if err != nil {
		t.Fatalf("delete failed: %v", err)
	}
	if removed != 1 {
		t.Fatalf("expected 1 removed, got %d", removed)
	}

	// Zip should now contain only b.txt.
	r, err := zip.OpenReader(zipPath)
	if err != nil {
		t.Fatalf("cannot open: %v", err)
	}
	defer r.Close()

	if len(r.File) != 1 {
		t.Fatalf("expected 1 file, got %d", len(r.File))
	}
	if r.File[0].Name != "b.txt" {
		t.Fatalf("expected b.txt, got %s", r.File[0].Name)
	}
}

// TestDeleteFromZipMissingNameDoesNothing checks that deleting a
// name that does not exist leaves the zip unchanged and reports 0.
func TestDeleteFromZipMissingNameDoesNothing(t *testing.T) {
	tmpDir := t.TempDir()

	fileA := filepath.Join(tmpDir, "a.txt")
	if err := os.WriteFile(fileA, []byte("alpha"), 0644); err != nil {
		t.Fatal(err)
	}
	zipPath := filepath.Join(tmpDir, "out.zip")
	if err := CreateZipFromPaths(zipPath, []string{fileA}); err != nil {
		t.Fatalf("create failed: %v", err)
	}

	removed, err := DeleteFromZip(zipPath, []string{"does-not-exist.txt"})
	if err != nil {
		t.Fatalf("delete failed: %v", err)
	}
	if removed != 0 {
		t.Fatalf("expected 0 removed, got %d", removed)
	}

	// Original file must still be there.
	r, err := zip.OpenReader(zipPath)
	if err != nil {
		t.Fatalf("cannot open: %v", err)
	}
	defer r.Close()
	if len(r.File) != 1 || r.File[0].Name != "a.txt" {
		t.Fatalf("zip changed unexpectedly: %+v", r.File)
	}
}