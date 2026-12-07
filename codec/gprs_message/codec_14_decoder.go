package gprs_message

import (
	"encoding/hex"
	"errors"

	"github.com/rojack96/gonika/internal/helpers"
	"github.com/rojack96/gonika/internal/parsers"
	"github.com/rojack96/gonika/models"
)

type codec14 struct {
	command       string
	avlDataPacket []byte
	builders      *helpers.Builders
	parser        parsers.BaseParser
}

func NewCodec14(avlDataPacket []byte) *codec14 {
	return &codec14{
		avlDataPacket: avlDataPacket,
		builders:      helpers.NewBuilders(),
		parser:        parsers.NewBaseParser(),
	}
}

/* ---------- Response ----------*/

func (c *codec14) DecodeResponse() *models.ResponseMessage {
	var result models.ResponseMessage

	data := helpers.ResponseDataMappingCodec14(c.avlDataPacket)

	result.Preamble = c.parser.Preamble(data.Preamble)
	result.DataSize = c.parser.Parse4bytes(data.DataSize)
	result.CodecID = c.parser.CodecID(data.CodecID)
	result.ResponseQuantity1 = c.parser.Quantity(data.ResponseQuantity1)
	result.Type = c.parser.Type(data.Type)
	result.ResponseSize = c.parser.Parse4bytes(data.ResponseSize)
	result.Response = string(data.Response)
	result.ResponseQuantity2 = c.parser.Quantity(data.ResponseQuantity2)
	result.Crc16 = c.parser.Crc16(data.Crc16)
	imei := data.RawCodecSpecificParam.(models.RawCodec14).Imei
	codecSpecificParam := models.Codec14{Imei: hex.EncodeToString(imei[:])}
	result.CodecSpecificParam = codecSpecificParam

	return &result
}

/* ---------- Command ----------*/

func (c *codec14) DecodeCommand() (*models.CommandMessage, error) {
	return nil, errors.New("DecodeCommand is not supported for codec14")
}

func (c *codec14) SetCommand(cmd string) {
	c.command = cmd
}
