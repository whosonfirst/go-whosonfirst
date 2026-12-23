package export

import (
	"bytes"
	"context"
	"fmt"
	"io"

	"github.com/whosonfirst/go-whosonfirst/v5/export/properties"
	"github.com/whosonfirst/go-whosonfirst/v5/feature/alt"
	"github.com/whosonfirst/go-whosonfirst/v5/format"
	"github.com/whosonfirst/go-whosonfirst/v5/validate"
)

// Export will perform all the steps necessary to "export" (as in create or update) 'feature' taking care to ensure correct formatting, default values and validation. It returns a boolean value indicating whether the feature was changed during the export process. If preparing 'feature' produces no changes (other than formatting and wof:lastmodified) the original bytes are returned, having only had their geometry validated.
func Export(ctx context.Context, feature []byte) (bool, []byte, error) {

	var new_feature []byte

	err := validate.ValidateGeometry(feature)

	if err != nil {
		return false, nil, fmt.Errorf("Failed to validate geometry, %w", err)
	}

	tmp_feature, err := properties.RemoveTimestamps(ctx, feature)

	if err != nil {
		return false, nil, fmt.Errorf("Failed to remove timestamps from input record, %w", err)
	}

	tmp_feature, err = format.FormatBytes(tmp_feature)

	if err != nil {
		return false, nil, fmt.Errorf("Failed to format tmp input record, %w", err)
	}

	is_alt := alt.IsAlt(feature)

	if is_alt {
		new_feature, err = PrepareAltFeatureWithoutTimestamps(ctx, feature)
	} else {
		new_feature, err = PrepareFeatureWithoutTimestamps(ctx, feature)
	}

	if err != nil {
		return false, nil, fmt.Errorf("Failed to prepare input record, %w", err)
	}

	new_feature, err = format.FormatBytes(new_feature)

	if err != nil {
		return false, nil, fmt.Errorf("Failed to format tmp record, %w", err)
	}

	if bytes.Equal(bytes.TrimSpace(tmp_feature), bytes.TrimSpace(new_feature)) {
		return false, feature, nil
	}

	new_feature, err = PrepareTimestamps(ctx, new_feature)

	if err != nil {
		return true, nil, fmt.Errorf("Failed to prepare record, %w", err)
	}

	if is_alt {
		err = validate.ValidateAlt(new_feature)
	} else {
		err = validate.Validate(new_feature)
	}

	if err != nil {
		return true, nil, fmt.Errorf("Failed to validate record, %w", err)
	}

	new_feature, err = format.FormatBytes(new_feature)

	if err != nil {
		return true, nil, fmt.Errorf("Failed to format record, %w", err)
	}

	return true, new_feature, nil
}

// ExportEdited exports 'new_feature', an edited version of 'old_feature', using ex. Use it in preference to [Export]
// whenever the previous version of a record is available: [Export] only sees the edited record, so if that is already
// correctly formatted and complete it is reported as unchanged and wof:lastmodified is not updated. If the two records
// differ (see [HasChanges]) the result always has updated timestamps and has been validated. It returns a boolean value
// indicating whether the returned record was changed.
func ExportEdited(ctx context.Context, ex Exporter, old_feature []byte, new_feature []byte) (bool, []byte, error) {

	edited, err := HasChanges(ctx, old_feature, new_feature)

	if err != nil {
		return false, nil, fmt.Errorf("Failed to determine whether feature has changes, %w", err)
	}

	exported, body, err := ex.Export(ctx, new_feature)

	if err != nil {
		return exported, nil, err
	}

	if exported || !edited {
		return exported, body, nil
	}

	body, err = PrepareTimestamps(ctx, body)

	if err != nil {
		return true, nil, fmt.Errorf("Failed to prepare record, %w", err)
	}

	if alt.IsAlt(body) {
		err = validate.ValidateAlt(body)
	} else {
		err = validate.Validate(body)
	}

	if err != nil {
		return true, nil, fmt.Errorf("Failed to validate record, %w", err)
	}

	body, err = format.FormatBytes(body)

	if err != nil {
		return true, nil, fmt.Errorf("Failed to format record, %w", err)
	}

	return true, body, nil
}

// WriteExportIfChanged calls [Export] and writes the resulting bytes to wr only if the feature changed. It reports whether the feature changed, even if writing fails.
func WriteExportIfChanged(ctx context.Context, feature []byte, wr io.Writer) (bool, error) {

	has_changed, body, err := Export(ctx, feature)

	if err != nil {
		return has_changed, fmt.Errorf("Failed to export feature, %w", err)
	}

	if !has_changed {
		return false, nil
	}

	r := bytes.NewReader(body)
	_, err = io.Copy(wr, r)

	if err != nil {
		return true, fmt.Errorf("Failed to copy feature to writer, %w", err)
	}

	return true, nil
}

// HasChanges returns a boolean value indicating whether 'old_feature' and 'new_feature' have changes (independent of wof:lastmodified and formatting).
func HasChanges(ctx context.Context, old_feature []byte, new_feature []byte) (bool, error) {

	old_tmp, err := properties.RemoveTimestamps(ctx, old_feature)

	if err != nil {
		return false, fmt.Errorf("Failed to remove timestamps from input record, %w", err)
	}

	old_tmp, err = format.FormatBytes(old_tmp)

	if err != nil {
		return false, fmt.Errorf("Failed to format old record, %w", err)
	}

	new_tmp, err := properties.RemoveTimestamps(ctx, new_feature)

	if err != nil {
		return false, fmt.Errorf("Failed to remove timestamps from new record, %w", err)
	}

	new_tmp, err = format.FormatBytes(new_tmp)

	if err != nil {
		return false, fmt.Errorf("Failed to format new record, %w", err)
	}

	if bytes.Equal(bytes.TrimSpace(old_tmp), bytes.TrimSpace(new_tmp)) {
		return false, nil
	}

	return true, nil
}
