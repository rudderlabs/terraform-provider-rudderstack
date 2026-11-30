package destinations_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"

	c "github.com/rudderlabs/terraform-provider-rudderstack/rudderstack/configs"
)

func TestWarehouseImmutableDefaultsRoundTrip(t *testing.T) {
	for _, name := range []string{"bigquery", "postgres", "redshift", "s3_datalake", "snowflake"} {
		t.Run(name, func(t *testing.T) {
			cm := c.Destinations.Entries()[name]

			api, err := cm.StateToAPI(`{}`)
			require.NoError(t, err)
			for _, key := range []string{"allowUsersContextTraits", "underscoreDivideNumbers"} {
				value := gjson.Get(api, key)
				require.True(t, value.Exists(), key)
				require.False(t, value.Bool(), key)
			}

			state, err := cm.APIToState(`{"allowUsersContextTraits":true,"underscoreDivideNumbers":true}`)
			require.NoError(t, err)
			api, err = cm.StateToAPI(state)
			require.NoError(t, err)
			for _, key := range []string{"allowUsersContextTraits", "underscoreDivideNumbers"} {
				require.True(t, gjson.Get(api, key).Bool(), key)
			}
		})
	}
}
