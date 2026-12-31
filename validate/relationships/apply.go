package relationships

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/tidwall/sjson"
)

// Apply writes a previously reviewed plan to local repo:// files. It returns the
// number written before any error. Earlier writes are not rolled back.
func Apply(ctx context.Context, plan []Correction) (int, error) {

	applied := 0

	// A supporting record may itself have been updated earlier in this batch.
	written := make(map[*record]*record)

	for _, fix := range plan {
		err := ctx.Err()

		if err != nil {
			return applied, err
		}

		r := fix.target

		if r == nil || r.FilePath == "" {
			return applied, fmt.Errorf("Writing corrections requires local repo:// records")
		}

		body, mode, err := snapshot(r)

		if err != nil {
			return applied, err
		}

		for _, witness := range fix.witnesses {
			updated_witness := written[witness]

			if updated_witness != nil {
				witness = updated_witness
			}

			_, _, err = snapshot(witness)

			if err != nil {
				return applied, err
			}
		}

		// A full WOF export can also rebuild hierarchy and belongsto.
		// Patch only the authorized fields without normalizing the document.
		updated := body

		for _, edit := range fix.changes {
			path := "properties." + edit.Path
			updated, err = sjson.SetBytes(updated, path, edit.Value)

			if err != nil {
				return applied, fmt.Errorf("Failed to update %s, %w", r.FilePath, err)
			}
		}

		err = replaceFile(r, updated, mode)

		if err != nil {
			return applied, fmt.Errorf("Failed to replace %s, %w", r.FilePath, err)
		}

		saved := *r
		saved.Digest = sha256.Sum256(updated)
		written[r] = &saved
		applied++
	}

	return applied, nil
}

func snapshot(r *record) ([]byte, os.FileMode, error) {

	info, err := os.Lstat(r.FilePath)

	if err != nil {
		return nil, 0, fmt.Errorf("Failed to inspect %s, %w", r.FilePath, err)
	}

	mode := info.Mode()

	if !mode.IsRegular() {
		return nil, 0, fmt.Errorf("Not a regular file: %s", r.FilePath)
	}

	body, err := os.ReadFile(r.FilePath)

	if err != nil {
		return nil, 0, fmt.Errorf("Failed to read %s, %w", r.FilePath, err)
	}

	digest := sha256.Sum256(body)

	if digest != r.Digest {
		return nil, 0, fmt.Errorf("File changed since validation: %s", r.FilePath)
	}

	return body, mode.Perm(), nil
}

func replaceFile(r *record, body []byte, mode os.FileMode) (err error) {

	dir := filepath.Dir(r.FilePath)
	tmp, err := os.CreateTemp(dir, ".validate-relationships-*~")

	if err != nil {
		return err
	}

	tmp_path := tmp.Name()

	defer func() {

		if err != nil {
			remove_err := os.Remove(tmp_path)
			err = errors.Join(err, remove_err)
		}
	}()
	err = tmp.Chmod(mode)

	if err == nil {
		_, err = tmp.Write(body)
	}

	if err == nil {
		err = tmp.Sync()
	}

	close_err := tmp.Close()
	err = errors.Join(err, close_err)

	if err != nil {
		return err
	}

	_, _, err = snapshot(r)

	if err != nil {
		return err
	}

	return os.Rename(tmp_path, r.FilePath)
}
