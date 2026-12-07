package device_data_sending

import (
	"encoding/hex"
	"errors"
	"fmt"

	"github.com/rojack96/gonika/codec/constant"
	"github.com/rojack96/gonika/internal/helpers"
	"github.com/rojack96/gonika/internal/parsers"
	"github.com/rojack96/gonika/models"
)

func NewCodec16Encoder() *codec16 {
	return &codec16{
		parser:  parsers.NewBaseParser(),
		builder: helpers.NewBuilders(),
	}
}

func (c *codec16) EncodeTCP(avlDataArray []models.AvlDataArrayEncoder) ([]byte, error) {
	var packet models.AvlDataPacketByteTCP

	nOfData := len(avlDataArray)
	if nOfData > 256 {
		return nil, errors.New("exceeded the number of data that can be entered")
	}

	packet.AvlDataPacketHeader.Preamble = [4]byte{0x00, 0x00, 0x00, 0x00}
	packet.AvlDataArray.CodecID = constant.Codec16
	packet.AvlDataArray.NumberOfData1 = byte(nOfData)
	packet.AvlDataArray.NumberOfData2 = byte(nOfData)

	for n := range nOfData {
		data, err := avlDataArrayBuilderCodec16(*c.builder, avlDataArray[n])
		if err != nil {
			return nil, err
		}
		packet.AvlDataArray.AvlData = append(packet.AvlDataArray.AvlData, data...)
	}

	packet.AvlDataPacketHeader.DataFieldLength = c.builder.DataFieldLength(packet)

	result := c.builder.MergeDataTCP(packet)
	packet.Crc16 = c.builder.Crc16Builder(result)

	result = append(result, packet.Crc16[:]...)

	return result, nil
}

func (c *codec16) EncodeUDP(imei string, avlDataArray []models.AvlDataArrayEncoder) ([]byte, error) {
	var packet models.AvlDataPacketByteUDP

	nOfData := len(avlDataArray)
	if nOfData > 256 {
		return nil, errors.New("exceeded the number of data that can be entered")
	}

	packet.UdpChannelHeader.Length = [2]byte{}
	packet.UdpChannelHeader.PacketID = [2]byte{}
	packet.UdpChannelHeader.NotUsableByte = 0x01
	packet.UdpAvlPacketHeader.AvlPacketID = 0x05
	packet.UdpAvlPacketHeader.ImeiLength = [2]byte{0x00, 0x0F}
	imeiByte, err := hex.DecodeString(imei)
	if err != nil {
		return nil, err
	}
	packet.UdpAvlPacketHeader.Imei = [15]byte(imeiByte)
	packet.AvlDataArray.CodecID = constant.Codec16
	packet.AvlDataArray.NumberOfData1 = byte(nOfData)
	packet.AvlDataArray.NumberOfData2 = byte(nOfData)

	for n := range nOfData {
		data, err := avlDataArrayBuilderCodec16(*c.builder, avlDataArray[n])
		if err != nil {
			return nil, err
		}
		packet.AvlDataArray.AvlData = append(packet.AvlDataArray.AvlData, data...)
	}

	result := c.builder.MergeDataUDP(packet)

	return result, nil
}

func avlDataArrayBuilderCodec16(b helpers.Builders, avlData models.AvlDataArrayEncoder) ([]byte, error) {
	result := make([]byte, 0)

	gps := avlData.GpsElementEncoder
	io, ok := avlData.AvlDataEncoder.(models.Codec16Encoder)
	if !ok {
		return nil, fmt.Errorf("invalid AVL data encoder for Codec 16: got %T, want models.Codec16Encoder", avlData.AvlDataEncoder)
	}

	nOfOneByte := uint8(len(io.OneByte))
	nOfTwoByte := uint8(len(io.TwoByte))
	nOfFourByte := uint8(len(io.FourByte))
	nOfEightByte := uint8(len(io.EightByte))

	timestamp := b.Timestamp()
	priority := b.Priority()
	eventIo := b.EventIo2Byte()
	generationType := b.GenerationType()
	nOfTotalIo := nOfOneByte + nOfTwoByte + nOfFourByte + nOfEightByte

	result = append(result, timestamp[:]...)
	result = append(result, priority)

	err := b.GpsElement(&result, gps)
	if err != nil {
		return nil, err
	}

	result = append(result, eventIo[:]...)
	result = append(result, generationType)
	result = append(result, nOfTotalIo)

	result = append(result, nOfOneByte)
	for k, v := range io.OneByte {
		id := b.Uint16ToBytes(k)
		result = append(result, id[:]...)
		result = append(result, v)
	}

	result = append(result, nOfTwoByte)
	for k, v := range io.TwoByte {
		id := b.Uint16ToBytes(k)
		result = append(result, id[:]...)
		value := b.Uint16ToBytes(v)
		result = append(result, value[:]...)
	}

	result = append(result, nOfFourByte)
	for k, v := range io.FourByte {
		id := b.Uint16ToBytes(k)
		result = append(result, id[:]...)
		value := b.Uint32ToBytes(v)
		result = append(result, value[:]...)
	}

	result = append(result, nOfEightByte)
	for k, v := range io.EightByte {
		id := b.Uint16ToBytes(k)
		result = append(result, id[:]...)
		value := b.Uint64ToBytes(v)
		result = append(result, value[:]...)
	}

	return result, nil
}
