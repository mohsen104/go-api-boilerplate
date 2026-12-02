package validator_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/yourorg/my-app/pkg/validator"
)

func TestDatabaseTextValidation(t *testing.T) {
	require.NoError(t, validator.Text("برنامه‌نویس شبانه\nدر تهران"))
	for _, s := range []string{"bad\x00name", string([]byte{0xff})} {
		require.Error(t, validator.Text(s))
		require.Error(t, validator.Struct(struct{ Name *string }{&s}))
	}
}
