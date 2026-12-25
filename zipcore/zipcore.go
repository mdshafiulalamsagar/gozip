package zipcore

import (
	"archive/zip"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// alreadyCompressedExts lists file extensions whose content is
// already compressed. For these we skip Deflate and store the
// file as-is.
var alreadyCompressedExts = map[string]bool{
	".jpg":  true, ".jpeg": true, ".png": true, ".gif": true, ".webp": true,
	".mp4":  true, ".mkv":  true, ".mov": true, ".avi": true, ".webm": true,
	".mp3":  true, ".ogg":  true, ".aac": true, ".opus": true,
	".zip":  true, ".gz":   true, ".bz2": true, ".xz":  true,
	".7z":   true, ".rar":  true, ".zst": true,
	".pdf":  true, ".docx": true, ".xlsx": true, ".pptx": true,
}

// isAlreadyCompressed reports whether the given name has an
// extension that is already compressed.
func isAlreadyCompressed(name string) bool {
	ext := strings.ToLower(filepath.Ext(name))
	return alreadyCompressedExts[ext]
}

// Progress reports byte-level progress to stderr. It is used by
// the "WithProgress" versions of the main functions. A nil
// *Progress means "do not print anything".
// Progress reports byte-level progress to stderr.
type Progress struct {
	Label     string
	Total     int64
	Done      int64
	Fancy     bool
	lastPrint time.Time
	finished  bool
}

// NewProgress creates a Progress. Fancy is set automatically based
// on whether stderr is a terminal; this decides whether a drawn
// bar or a plain percentage is shown.
func NewProgress(label string) *Progress {
	return &Progress{
		Label:     label,
		lastPrint: time.Now(),
		Fancy:     isTerminal(os.Stderr),
	}
}

// isTerminal reports whether f is a terminal device.
func isTerminal(f *os.File) bool {
	fi, err := f.Stat()
	if err != nil {
		return false
	}
	return (fi.Mode() & os.ModeCharDevice) != 0
}

// humanSize formats a byte count like "3.5 MB".
func humanSize(b int64) string {
	if b < 0 {
		return "0 B"
	}
	const unit = 1024
	if b < unit {
		return fmt.Sprintf("%d B", b)
	}
	div, exp := int64(unit), 0
	for n := b / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(b)/float64(div), "KMGTPE"[exp])
}

// Add records n more bytes done.
func (p *Progress) Add(n int64) {
	p.Done += n
	now := time.Now()
	if now.Sub(p.lastPrint) >= 100*time.Millisecond {
		p.lastPrint = now
		p.print()
	}
}

// print writes one progress line to stderr, using \r so that the
// same line is overwritten in place.
func (p *Progress) print() {
	pct := 0.0
	if p.Total > 0 {
		pct = float64(p.Done) * 100.0 / float64(p.Total)
		if pct > 100 {
			pct = 100
		}
	}

	if !p.Fancy {
		// Simple mode when stderr is not a terminal.
		fmt.Fprintf(os.Stderr, "\r%s: %5.1f%% (%d / %d bytes)",
			p.Label, pct, p.Done, p.Total)
		return
	}

	// Fancy mode: draw a bar with human-readable sizes.
	// \033[K clears from cursor to end of line so shorter
	// updates do not leave leftovers from longer ones.
	const barWidth = 30
	filled := int(pct / 100.0 * float64(barWidth))
	if filled > barWidth {
		filled = barWidth
	}
	bar := strings.Repeat("#", filled) + strings.Repeat("-", barWidth-filled)

	fmt.Fprintf(os.Stderr, "\r%s: [%s] %5.1f%% (%s / %s)\033[K",
		p.Label, bar, pct, humanSize(p.Done), humanSize(p.Total))
}

// Finish prints the final state and ends the line.
func (p *Progress) Finish() {
	if p == nil || p.finished {
		return
	}
	p.finished = true
	if p.Total == 0 {
		fmt.Fprintf(os.Stderr, "\r%s: done\n", p.Label)
		return
	}
	p.Done = p.Total
	p.print()
	fmt.Fprintln(os.Stderr)
}

// progressWriter wraps an io.Writer and forwards byte counts to a
// Progress. Used to track io.Copy progress.
type progressWriter struct {
	w io.Writer
	p *Progress
}

func (pw *progressWriter) Write(b []byte) (int, error) {
	n, err := pw.w.Write(b)
	pw.p.Add(int64(n))
	return n, err
}

// computeTotalSize walks the given paths and sums up file sizes.
// Uses the same ".." skip rule as addFileToZip so the total
// matches the amount of data that will actually be processed.
func computeTotalSize(paths []string) (int64, error) {
	var total int64
	for _, src := range paths {
		info, err := os.Stat(src)
		if err != nil {
			return 0, err
		}
		baseDir := filepath.Dir(src)
		if info.IsDir() {
			err = filepath.Walk(src, func(path string, fi os.FileInfo, walkErr error) error {
				if walkErr != nil {
					return walkErr
				}
				if fi.IsDir() {
					return nil
				}
				rel, err := filepath.Rel(baseDir, path)
				if err != nil {
					rel = filepath.Base(path)
				}
				if strings.Contains(rel, "..") {
					return nil
				}
				total += fi.Size()
				return nil
			})
			if err != nil {
				return 0, err
			}
		} else {
			rel, err := filepath.Rel(baseDir, src)
			if err != nil {
				rel = filepath.Base(src)
			}
			if !strings.Contains(rel, "..") {
				total += info.Size()
			}
		}
	}
	return total, nil
}

// CreateZipFromPaths creates a zip file at destZip from the given
// paths. This is the original function without progress.
func CreateZipFromPaths(destZip string, paths []string) error {
	return CreateZipFromPathsWithProgress(destZip, paths, nil)
}

// CreateZipFromPathsWithProgress is like CreateZipFromPaths but
// reports progress through p. If p is nil, no progress is shown.
func CreateZipFromPathsWithProgress(destZip string, paths []string, p *Progress) error {
	if p != nil {
		total, err := computeTotalSize(paths)
		if err != nil {
			return err
		}
		p.Total = total
	}

	outFile, err := os.Create(destZip)
	if err != nil {
		return err
	}
	defer outFile.Close()

	zw := zip.NewWriter(outFile)
	defer zw.Close()

	for _, src := range paths {
		info, err := os.Stat(src)
		if err != nil {
			return err
		}

		if info.IsDir() {
			err = filepath.Walk(src, func(path string, fi os.FileInfo, walkErr error) error {
				if walkErr != nil {
					return walkErr
				}
				if fi.IsDir() {
					return nil
				}
				return addFileToZip(zw, path, filepath.Dir(src), p)
			})
			if err != nil {
				return err
			}
		} else {
			if err := addFileToZip(zw, src, filepath.Dir(src), p); err != nil {
				return err
			}
		}
	}

	if p != nil {
		p.Finish()
	}
	return nil
}

// addFileToZip adds one file to the zip writer. The stored name
// is relative to baseDir. If p is not nil, byte counts are
// reported to p.
func addFileToZip(zw *zip.Writer, filePath, baseDir string, p *Progress) error {
	info, err := os.Stat(filePath)
	if err != nil {
		return err
	}

	rel, err := filepath.Rel(baseDir, filePath)
	if err != nil {
		rel = filepath.Base(filePath)
	}
	if strings.Contains(rel, "..") {
		return nil
	}

	header, err := zip.FileInfoHeader(info)
	if err != nil {
		return err
	}
	header.Name = filepath.ToSlash(rel)

	if isAlreadyCompressed(header.Name) {
		header.Method = zip.Store
	} else {
		header.Method = zip.Deflate
	}

	w, err := zw.CreateHeader(header)
	if err != nil {
		return err
	}

	srcFile, err := os.Open(filePath)
	if err != nil {
		return err
	}
	defer srcFile.Close()

	if p != nil {
		pw := &progressWriter{w: w, p: p}
		_, err = io.Copy(pw, srcFile)
	} else {
		_, err = io.Copy(w, srcFile)
	}
	return err
}

// ExtractZip extracts all files from zipFile into destDir.
// Original function without progress.
func ExtractZip(zipFile, destDir string) error {
	return ExtractZipWithProgress(zipFile, destDir, nil)
}

// ExtractZipWithProgress is like ExtractZip but reports progress
// through p. If p is nil, no progress is shown.
func ExtractZipWithProgress(zipFile, destDir string, p *Progress) error {
	r, err := zip.OpenReader(zipFile)
	if err != nil {
		return err
	}
	defer r.Close()

	if err := os.MkdirAll(destDir, 0755); err != nil {
		return err
	}

	// Pre-compute total uncompressed size for the progress bar.
	if p != nil {
		var total int64
		for _, f := range r.File {
			if !f.FileInfo().IsDir() {
				total += int64(f.UncompressedSize64)
			}
		}
		p.Total = total
	}

	for _, f := range r.File {
		if strings.Contains(f.Name, "..") {
			continue
		}

		target := filepath.Join(destDir, f.Name)

		if f.FileInfo().IsDir() {
			if err := os.MkdirAll(target, 0755); err != nil {
				return err
			}
			continue
		}

		if err := os.MkdirAll(filepath.Dir(target), 0755); err != nil {
			return err
		}

		if err := extractSingleFile(f, target, p); err != nil {
			return err
		}
	}

	if p != nil {
		p.Finish()
	}
	return nil
}

// extractSingleFile writes one zip entry to target on disk.
// If p is not nil, byte counts are reported to p.
func extractSingleFile(f *zip.File, target string, p *Progress) error {
	rc, err := f.Open()
	if err != nil {
		return err
	}
	defer rc.Close()

	out, err := os.OpenFile(target, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, f.Mode())
	if err != nil {
		return err
	}
	defer out.Close()

	if p != nil {
		pw := &progressWriter{w: out, p: p}
		_, err = io.Copy(pw, rc)
	} else {
		_, err = io.Copy(out, rc)
	}
	return err
}

// ZipEntry describes one item inside a zip file.
type ZipEntry struct {
	Name           string
	OriginalSize   uint64
	CompressedSize uint64
	Method         uint16
	Modified       time.Time
}

// ListZip returns a slice describing every item in zipFile.
func ListZip(zipFile string) ([]ZipEntry, error) {
	r, err := zip.OpenReader(zipFile)
	if err != nil {
		return nil, err
	}
	defer r.Close()

	entries := make([]ZipEntry, 0, len(r.File))
	for _, f := range r.File {
		entries = append(entries, ZipEntry{
			Name:           f.Name,
			OriginalSize:   f.UncompressedSize64,
			CompressedSize: f.CompressedSize64,
			Method:         f.Method,
			Modified:       f.Modified,
		})
	}
	return entries, nil
}

// ZipSummary holds overall statistics about a zip file.
type ZipSummary struct {
	FileCount       int
	TotalOriginal   uint64
	TotalCompressed uint64
	SavedBytes      uint64
	SavedPercent    float64
}

// SummarizeZip reads zipFile and returns totals for all entries.
func SummarizeZip(zipFile string) (ZipSummary, error) {
	r, err := zip.OpenReader(zipFile)
	if err != nil {
		return ZipSummary{}, err
	}
	defer r.Close()

	var s ZipSummary
	s.FileCount = len(r.File)
	for _, f := range r.File {
		s.TotalOriginal += f.UncompressedSize64
		s.TotalCompressed += f.CompressedSize64
	}

	if s.TotalOriginal > 0 {
		if s.TotalOriginal > s.TotalCompressed {
			s.SavedBytes = s.TotalOriginal - s.TotalCompressed
		}
		s.SavedPercent = float64(s.SavedBytes) * 100.0 / float64(s.TotalOriginal)
	}
	return s, nil
}

// VerifyZip reads every entry in zipFile end-to-end so the zip
// reader can check each entry's CRC32. Any problem is reported
// as a string in the returned slice.
func VerifyZip(zipFile string) ([]string, error) {
	r, err := zip.OpenReader(zipFile)
	if err != nil {
		return nil, err
	}
	defer r.Close()

	var problems []string
	for _, f := range r.File {
		if f.FileInfo().IsDir() {
			continue
		}

		rc, err := f.Open()
		if err != nil {
			problems = append(problems, fmt.Sprintf("%s: cannot open: %v", f.Name, err))
			continue
		}

		_, err = io.Copy(io.Discard, rc)
		rc.Close()
		if err != nil {
			problems = append(problems, fmt.Sprintf("%s: %v", f.Name, err))
		}
	}

	return problems, nil
}

// collectNames returns the set of entry names that addPaths would
// produce inside a zip. Used by UpdateZip.
func collectNames(paths []string) (map[string]bool, error) {
	names := map[string]bool{}
	for _, src := range paths {
		info, err := os.Stat(src)
		if err != nil {
			return nil, err
		}
		baseDir := filepath.Dir(src)

		if info.IsDir() {
			err = filepath.Walk(src, func(path string, fi os.FileInfo, walkErr error) error {
				if walkErr != nil {
					return walkErr
				}
				if fi.IsDir() {
					return nil
				}
				rel, err := filepath.Rel(baseDir, path)
				if err != nil {
					rel = filepath.Base(path)
				}
				if strings.Contains(rel, "..") {
					return nil
				}
				names[filepath.ToSlash(rel)] = true
				return nil
			})
			if err != nil {
				return nil, err
			}
		} else {
			rel, err := filepath.Rel(baseDir, src)
			if err != nil {
				rel = filepath.Base(src)
			}
			if !strings.Contains(rel, "..") {
				names[filepath.ToSlash(rel)] = true
			}
		}
	}
	return names, nil
}

// copyZipEntry copies one entry from an old zip into a new zip
// writer without recompressing its data.
func copyZipEntry(zw *zip.Writer, f *zip.File) error {
	hdr := f.FileHeader

	rc, err := f.OpenRaw()
	if err != nil {
		return err
	}

	w, err := zw.CreateRaw(&hdr)
	if err != nil {
		return err
	}

	_, err = io.Copy(w, rc)
	return err
}

// UpdateZip adds or replaces entries in an existing zip file.
func UpdateZip(zipPath string, addPaths []string) error {
	cleanZip := filepath.Clean(zipPath)
	for _, p := range addPaths {
		if filepath.Clean(p) == cleanZip {
			return fmt.Errorf("cannot add the zip file to itself: %s", p)
		}
	}

	oldReader, err := zip.OpenReader(zipPath)
	if err != nil {
		return fmt.Errorf("cannot open existing zip: %w", err)
	}
	defer oldReader.Close()

	newNames, err := collectNames(addPaths)
	if err != nil {
		return err
	}

	tmpFile, err := os.CreateTemp(filepath.Dir(zipPath), ".gozip-update-*.zip")
	if err != nil {
		return err
	}
	tmpName := tmpFile.Name()

	cleanup := func() {
		tmpFile.Close()
		os.Remove(tmpName)
	}

	zw := zip.NewWriter(tmpFile)

	for _, f := range oldReader.File {
		if newNames[f.Name] {
			continue
		}
		if err := copyZipEntry(zw, f); err != nil {
			zw.Close()
			cleanup()
			return err
		}
	}

	for _, src := range addPaths {
		info, err := os.Stat(src)
		if err != nil {
			zw.Close()
			cleanup()
			return err
		}
		if info.IsDir() {
			err = filepath.Walk(src, func(path string, fi os.FileInfo, walkErr error) error {
				if walkErr != nil {
					return walkErr
				}
				if fi.IsDir() {
					return nil
				}
				return addFileToZip(zw, path, filepath.Dir(src), nil)
			})
			if err != nil {
				zw.Close()
				cleanup()
				return err
			}
		} else {
			if err := addFileToZip(zw, src, filepath.Dir(src), nil); err != nil {
				zw.Close()
				cleanup()
				return err
			}
		}
	}

	if err := zw.Close(); err != nil {
		cleanup()
		return err
	}
	if err := tmpFile.Close(); err != nil {
		os.Remove(tmpName)
		return err
	}

	if err := os.Rename(tmpName, zipPath); err != nil {
		os.Remove(tmpName)
		return err
	}
	return nil
}

// DeleteFromZip removes the named entries from an existing zip file.
func DeleteFromZip(zipPath string, names []string) (int, error) {
	if len(names) == 0 {
		return 0, fmt.Errorf("no file names given to delete")
	}

	toDelete := map[string]bool{}
	for _, n := range names {
		toDelete[filepath.ToSlash(n)] = true
	}

	oldReader, err := zip.OpenReader(zipPath)
	if err != nil {
		return 0, fmt.Errorf("cannot open existing zip: %w", err)
	}
	defer oldReader.Close()

	tmpFile, err := os.CreateTemp(filepath.Dir(zipPath), ".gozip-delete-*.zip")
	if err != nil {
		return 0, err
	}
	tmpName := tmpFile.Name()

	cleanup := func() {
		tmpFile.Close()
		os.Remove(tmpName)
	}

	zw := zip.NewWriter(tmpFile)

	removed := 0
	for _, f := range oldReader.File {
		if toDelete[f.Name] {
			removed++
			continue
		}
		if err := copyZipEntry(zw, f); err != nil {
			zw.Close()
			cleanup()
			return 0, err
		}
	}

	if err := zw.Close(); err != nil {
		cleanup()
		return 0, err
	}
	if err := tmpFile.Close(); err != nil {
		os.Remove(tmpName)
		return 0, err
	}

	if err := os.Rename(tmpName, zipPath); err != nil {
		os.Remove(tmpName)
		return 0, err
	}
	return removed, nil
}