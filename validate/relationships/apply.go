package relationships

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/tidwall/sjson"
)

// Apply writes a previously reviewed plan to local repo:// files. It returns the
// number written before any error. Earlier writes are not rolled back.
//
// If a supporting witness record is itself modified earlier in the same batch,
// its updated digest is accepted; this relies on current repairs being safe
// with respect to later repairs (hierarchy additions are monotonic and status
// updates do not alter deprecation or supersession links).
//
// All file inspections, reads, temp-file writes, and renames are scoped to each
// repository's data directory via os.Root to prevent symlink escapes.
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

		root, err := openDataRoot(r)

		if err != nil {
			return applied, err
		}

		body, mode, err := snapshot(root, r)

		if err != nil {
			close_err := root.Close()
			return applied, errors.Join(err, close_err)
		}

		for _, witness := range fix.witnesses {
			updated_witness := written[witness]

			if updated_witness != nil {
				witness = updated_witness
			}

			witness_root, open_err := openDataRoot(witness)

			if open_err != nil {
				close_err := root.Close()
				return applied, errors.Join(open_err, close_err)
			}

			_, _, snap_err := snapshot(witness_root, witness)
			close_err := witness_root.Close()

			if snap_err != nil || close_err != nil {
				root_close_err := root.Close()
				return applied, errors.Join(snap_err, close_err, root_close_err)
			}
		}

		// A full WOF export can also rebuild hierarchy and belongsto.
		// Patch only the authorized fields without normalizing the document.
		updated := body

		for _, edit := range fix.changes {
			path := "properties." + edit.Path
			updated, err = sjson.SetBytes(updated, path, edit.Value)

			if err != nil {
				close_err := root.Close()
				return applied, errors.Join(fmt.Errorf("Failed to update %s, %w", r.FilePath, err), close_err)
			}
		}

		err = replaceFile(root, r, updated, mode)
		close_err := root.Close()
		err = errors.Join(err, close_err)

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

func openDataRoot(r *record) (*os.Root, error) {

	data_dir := filepath.Join(r.Source, "data")
	root, err := os.OpenRoot(data_dir)

	if err != nil {
		return nil, fmt.Errorf("Failed to open repository data directory %s, %w", data_dir, err)
	}

	return root, nil
}

func snapshot(root *os.Root, r *record) ([]byte, os.FileMode, error) {

	info, err := root.Lstat(r.Path)

	if err != nil {
		return nil, 0, fmt.Errorf("Failed to inspect %s, %w", r.FilePath, err)
	}

	mode := info.Mode()

	if !mode.IsRegular() {
		return nil, 0, fmt.Errorf("Not a regular file: %s", r.FilePath)
	}

	body, err := root.ReadFile(r.Path)

	if err != nil {
		return nil, 0, fmt.Errorf("Failed to read %s, %w", r.FilePath, err)
	}

	digest := sha256.Sum256(body)

	if digest != r.Digest {
		return nil, 0, fmt.Errorf("File changed since validation: %s", r.FilePath)
	}

	return body, mode.Perm(), nil
}

func replaceFile(root *os.Root, r *record, body []byte, mode os.FileMode) (err error) {

	var suffix [8]byte
	_, err = rand.Read(suffix[:])

	if err != nil {
		return fmt.Errorf("Failed to generate temporary filename, %w", err)
	}

	dir := filepath.Dir(r.Path)
	name := ".validate-relationships-" + hex.EncodeToString(suffix[:]) + "~"
	tmp_rel := filepath.Join(dir, name)

	tmp, err := root.OpenFile(tmp_rel, os.O_CREATE|os.O_EXCL|os.O_WRONLY, mode)

	if err != nil {
		return err
	}

	defer func() {

		if err != nil {
			remove_err := root.Remove(tmp_rel)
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

	_, _, err = snapshot(root, r)

	if err != nil {
		return err
	}

	return root.Rename(tmp_rel, r.Path)
}
