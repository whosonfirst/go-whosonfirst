package properties

import (
	"context"

	"github.com/sfomuseum/go-edtf"
	"github.com/sfomuseum/go-edtf/parser"
	"github.com/tidwall/gjson"
	"github.com/tidwall/sjson"
	wof_properties "github.com/whosonfirst/go-whosonfirst/v5/feature/properties"
)

// dateFmt is the time layout used for the "date:" upper and lower properties.
const dateFmt string = "2006-01-02"

// EnsureEDTF calls EnsureInception and then EnsureCessation on feature.
func EnsureEDTF(ctx context.Context, feature []byte) ([]byte, error) {

	feature, err := EnsureInception(ctx, feature)

	if err != nil {
		return nil, err
	}

	feature, err = EnsureCessation(ctx, feature)

	if err != nil {
		return nil, err
	}

	return feature, nil
}

// EnsureInception ensures feature has an edtf:inception property (defaulting to an empty string if absent) and updates the
// corresponding date:inception_upper and date:inception_lower properties, removing them for unknown or open values.
func EnsureInception(ctx context.Context, feature []byte) ([]byte, error) {
	return updatePath(feature, wof_properties.PATH_EDTF_INCEPTION, wof_properties.PATH_DATE_INCEPTION_UPPER, wof_properties.PATH_DATE_INCEPTION_LOWER)
}

// EnsureCessation ensures feature has an edtf:cessation property (defaulting to an empty string if absent) and updates the
// corresponding date:cessation_upper and date:cessation_lower properties, removing them for unknown or open values.
func EnsureCessation(ctx context.Context, feature []byte) ([]byte, error) {
	return updatePath(feature, wof_properties.PATH_EDTF_CESSATION, wof_properties.PATH_DATE_CESSATION_UPPER, wof_properties.PATH_DATE_CESSATION_LOWER)
}

// updatePath calls setProperties with the EDTF value found at 'path' in feature, or edtf.UNKNOWN if there is none.
func updatePath(feature []byte, path string, upperPath string, lowerPath string) ([]byte, error) {

	property := gjson.GetBytes(feature, path)

	if !property.Exists() {
		return setProperties(feature, edtf.UNKNOWN, path, upperPath, lowerPath)
	}

	edtfStr := property.String()

	return setProperties(feature, edtfStr, path, upperPath, lowerPath)
}

// setProperties writes 'edtfStr' (converting legacy 2012 open and unknown values) to 'path' and then updates, or for
// unknown and open values removes, the properties at 'upperPath' and 'lowerPath'.
func setProperties(feature []byte, edtfStr string, path string, upperPath, lowerPath string) ([]byte, error) {

	switch edtfStr {
	case edtf.OPEN_2012:
		edtfStr = edtf.OPEN
	case edtf.UNKNOWN_2012:
		edtfStr = edtf.UNKNOWN
	}

	feature, err := sjson.SetBytes(feature, path, edtfStr)

	if err != nil {
		return nil, SetPropertyFailed(path, err)
	}

	switch edtfStr {
	case edtf.UNKNOWN, edtf.OPEN:
		return removeUpperLower(feature, upperPath, lowerPath)
	default:
		return setUpperLower(feature, edtfStr, upperPath, lowerPath)
	}
}

// setUpperLower parses 'edtfStr' and writes its upper and lower dates to 'upperPath' and 'lowerPath', removing the
// property for an end of an interval which is open or unknown.
func setUpperLower(feature []byte, edtfStr string, upperPath string, lowerPath string) ([]byte, error) {

	dt, err := parser.ParseString(edtfStr)

	if err != nil {
		return nil, err
	}

	// Intervals like "2019/.." or "/2019" have no date at one end

	start_date := dt.Start.Lower
	no_lower := start_date.Timestamp == nil && (start_date.Open || start_date.Unknown)

	if no_lower {

		feature, err = sjson.DeleteBytes(feature, lowerPath)

		if err != nil {
			return nil, RemovePropertyFailed(lowerPath, err)
		}

	} else {

		lower_time, err := dt.Lower()

		if err != nil {
			return nil, err
		}

		feature, err = sjson.SetBytes(feature, lowerPath, lower_time.Format(dateFmt))

		if err != nil {
			return nil, SetPropertyFailed(lowerPath, err)
		}
	}

	end_date := dt.End.Upper
	no_upper := end_date.Timestamp == nil && (end_date.Open || end_date.Unknown)

	if no_upper {

		feature, err = sjson.DeleteBytes(feature, upperPath)

		if err != nil {
			return nil, RemovePropertyFailed(upperPath, err)
		}

	} else {

		upper_time, err := dt.Upper()

		if err != nil {
			return nil, err
		}

		feature, err = sjson.SetBytes(feature, upperPath, upper_time.Format(dateFmt))

		if err != nil {
			return nil, SetPropertyFailed(upperPath, err)
		}
	}

	return feature, nil
}

// removeUpperLower removes the properties at 'upperPath' and 'lowerPath' from feature.
func removeUpperLower(feature []byte, upperPath string, lowerPath string) ([]byte, error) {

	feature, err := sjson.DeleteBytes(feature, upperPath)

	if err != nil {
		return nil, RemovePropertyFailed(upperPath, err)
	}

	feature, err = sjson.DeleteBytes(feature, lowerPath)

	if err != nil {
		return nil, RemovePropertyFailed(lowerPath, err)
	}

	return feature, nil
}
