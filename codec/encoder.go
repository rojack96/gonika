package codec

import (
	"fmt"

	"github.com/rojack96/gonika/codec/constant"
	dds "github.com/rojack96/gonika/codec/device_data_sending"
	gprs "github.com/rojack96/gonika/codec/gprs_message"
	m "github.com/rojack96/gonika/models"
)

type AvlEncoder interface {
	EncodeTCP(avlDataArray []m.AvlDataArrayEncoder) ([]byte, error)
	EncodeUDP(imei string, avlDataArray []m.AvlDataArrayEncoder) ([]byte, error)
}

type GprsEncoder interface {
	Encode() []byte
}

// Deprecated: Use NewEncoder instead.
// DeviceDataSendingEncoderFactory creates a new AvlEncoder based on the provided codec ID.
func DeviceDataSendingEncoderFactory(codecID byte) (AvlEncoder, error) {
	return NewEncoder(codecID)
}

// NewEncoder creates a new AvlEncoder based on the provided codec ID.
// It returns the appropriate encoder implementation for the specified codec.
func NewEncoder(codecID byte) (AvlEncoder, error) {
	switch codecID {
	case constant.Codec8:
		return dds.NewCodec8Encoder(), nil
	case constant.Codec8ext:
		return dds.NewCodec8ExtEncoder(), nil
	case constant.Codec16:
		return dds.NewCodec16Encoder(), nil
	default:
		return nil, fmt.Errorf("unsupported codec: 0x%X", codecID)
	}
}

func NewGprsMessageEncoder(codecID byte) (GprsEncoder, error) {
	switch codecID {
	case constant.Codec12:
		return gprs.NewCodec12Encoder(), nil
	case constant.Codec13:
		return gprs.NewCodec13Encoder(), nil
	case constant.Codec14:
		return gprs.NewCodec14Encoder(), nil
	default:
		return nil, fmt.Errorf("unsupported codec: 0x%X", codecID)
	}
}
