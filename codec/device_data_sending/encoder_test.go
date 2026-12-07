package device_data_sending

import (
	"strings"
	"testing"

	"github.com/rojack96/gonika/models"
)

func TestEncodeTCPRejectsMismatchedModel(t *testing.T) {
	tests := []struct {
		name    string
		encoder interface {
			EncodeTCP([]models.AvlDataArrayEncoder) ([]byte, error)
		}
		model models.AvlDataEncoder
		want  string
	}{
		{name: "Codec8", encoder: NewCodec8Encoder(), model: models.Codec16Encoder{}, want: "models.Codec8Encoder"},
		{name: "Codec8Ext", encoder: NewCodec8ExtEncoder(), model: models.Codec8Encoder{}, want: "models.Codec8ExtEncoder"},
		{name: "Codec16", encoder: NewCodec16Encoder(), model: models.Codec8Encoder{}, want: "models.Codec16Encoder"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := tt.encoder.EncodeTCP([]models.AvlDataArrayEncoder{{AvlDataEncoder: tt.model}})
			if err == nil {
				t.Fatal("EncodeTCP returned nil error")
			}
			if !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("error = %q, want it to contain %q", err, tt.want)
			}
		})
	}
}
