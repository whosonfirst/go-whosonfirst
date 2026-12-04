package properties

import (
	"context"

	"github.com/tidwall/gjson"
	"github.com/tidwall/sjson"
	wof_properties "github.com/whosonfirst/go-whosonfirst/v4/feature/properties"
	"github.com/whosonfirst/go-whosonfirst/v4/id"
)

func EnsureWOFIdAlt(ctx context.Context, feature []byte) ([]byte, error) {

	rsp := gjson.GetBytes(feature, wof_properties.PATH_WOF_ID)

	if !rsp.Exists() {
		return nil, wof_properties.MissingProperty(wof_properties.PATH_WOF_ID)
	}

	return feature, nil
}

func EnsureWOFId(ctx context.Context, feature []byte) ([]byte, error) {

	var wof_id int64

	rsp := gjson.GetBytes(feature, wof_properties.PATH_WOF_ID)

	if rsp.Exists() {

		wof_id = rsp.Int()

	} else {

		i, err := id.NewId(ctx)

		if err != nil {
			return nil, err
		}

		wof_id = i

		feature, err = sjson.SetBytes(feature, wof_properties.PATH_WOF_ID, wof_id)

		if err != nil {
			return nil, SetPropertyFailed(wof_properties.PATH_WOF_ID, err)
		}
	}

	feature, err := sjson.SetBytes(feature, wof_properties.PATH_ID, wof_id)

	if err != nil {
		return nil, SetPropertyFailed(wof_properties.PATH_ID, err)
	}

	return feature, nil
}
