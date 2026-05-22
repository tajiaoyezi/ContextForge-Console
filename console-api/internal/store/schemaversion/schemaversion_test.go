package schemaversion

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

type dummyRecord struct {
	version uint
}

func (d dummyRecord) SchemaVersion() uint {
	return d.version
}

func TestSchemaVersion(t *testing.T) {
	t.Run("TEST-1.4.3: WithVersion puts version into map", func(t *testing.T) {
		record := dummyRecord{version: 42}
		fields := make(map[string]any)

		WithVersion(record, fields)

		assert.Contains(t, fields, Column)
		assert.Equal(t, uint(42), fields[Column])
	})

	t.Run("TEST-1.4.3: ValidateRead checks version compatibility", func(t *testing.T) {
		fields := map[string]any{
			Column: uint(42),
		}

		// Correct version should not return error
		err := ValidateRead(fields, 42)
		assert.NoError(t, err)

		// Mismatched version should return error
		err = ValidateRead(fields, 43)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "version mismatch")

		// Missing version should return error
		err = ValidateRead(map[string]any{}, 42)
		assert.Error(t, err)
	})
}
