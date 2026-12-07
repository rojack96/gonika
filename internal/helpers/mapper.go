package helpers

import (
	"github.com/rojack96/gonika/models"
)

func DataMapping(avlDataPacket []byte) *models.AvlDataPacketByteTCP {

	if len(avlDataPacket) == 0 {
		return nil
	}

	avlDataPacketHeader := models.AvlDataPacketHeader{
		Preamble:        [4]byte(avlDataPacket[0:4]),
		DataFieldLength: [4]byte(avlDataPacket[4:8]),
	}

	avlDataArray := models.AvlDataArray{
		CodecID:       avlDataPacket[8],
		NumberOfData1: avlDataPacket[9],
		AvlData:       avlDataPacket[10 : len(avlDataPacket)-5],
		NumberOfData2: avlDataPacket[len(avlDataPacket)-5],
	}

	result := models.AvlDataPacketByteTCP{
		AvlDataPacketHeader: avlDataPacketHeader,
		AvlDataArray:        avlDataArray,
		Crc16:               [4]byte(avlDataPacket[len(avlDataPacket)-4:]),
	}

	return &result
}

func UdpDataMapping(avlDataPacket []byte) *models.AvlDataPacketByteUDP {

	if len(avlDataPacket) == 0 {
		return nil
	}

	udpChannelHeader := models.UdpChannelHeader{
		Length:        [2]byte(avlDataPacket[0:4]),
		PacketID:      [2]byte(avlDataPacket[4:8]),
		NotUsableByte: avlDataPacket[8],
	}

	avlPacketHeader := models.UdpAvlPacketHeader{
		AvlPacketID: avlDataPacket[9],
		ImeiLength:  [2]byte(avlDataPacket[10:12]),
		Imei:        [15]byte(avlDataPacket[12:26]),
	}

	avlDataArray := models.AvlDataArray{
		CodecID:       avlDataPacket[26],
		NumberOfData1: avlDataPacket[27],
		AvlData:       avlDataPacket[28 : len(avlDataPacket)-1],
		NumberOfData2: avlDataPacket[len(avlDataPacket)-1],
	}

	result := models.AvlDataPacketByteUDP{
		UdpChannelHeader:   udpChannelHeader,
		UdpAvlPacketHeader: avlPacketHeader,
		AvlDataArray:       avlDataArray,
	}

	return &result
}

/* ---------- Codec12 ---------- */

func CommandDataMappingCodec12(responseData []byte) *models.RawCommandMessage {
	if len(responseData) == 0 {
		return nil
	}

	result := models.RawCommandMessage{
		Preamble:         [4]byte(responseData[0:4]),
		DataSize:         [4]byte(responseData[4:8]),
		CodecID:          responseData[8],
		CommandQuantity1: responseData[9],
		Type:             responseData[10],
		CommandSize:      [4]byte(responseData[11:15]),
		Command:          responseData[15 : len(responseData)-5],
		CommandQuantity2: responseData[len(responseData)-5],
		Crc16:            [4]byte(responseData[len(responseData)-4:]),
	}

	return &result
}

func ResponseDataMappingCodec12(responseData []byte) *models.RawResponseMessage {
	if len(responseData) == 0 {
		return nil
	}

	result := models.RawResponseMessage{
		Preamble:          [4]byte(responseData[0:4]),
		DataSize:          [4]byte(responseData[4:8]),
		CodecID:           responseData[8],
		ResponseQuantity1: responseData[9],
		Type:              responseData[10],
		ResponseSize:      [4]byte(responseData[11:15]),
		Response:          responseData[15 : len(responseData)-5],
		ResponseQuantity2: responseData[len(responseData)-5],
		Crc16:             [4]byte(responseData[len(responseData)-4:]),
	}

	return &result
}

/* ---------- Codec13 ---------- */

func ResponseDataMappingCodec13(responseData []byte) *models.RawResponseMessage {
	if len(responseData) == 0 {
		return nil
	}

	result := models.RawResponseMessage{
		Preamble:          [4]byte(responseData[0:4]),
		DataSize:          [4]byte(responseData[4:8]),
		CodecID:           responseData[8],
		ResponseQuantity1: responseData[9],
		Type:              responseData[10],
		ResponseSize:      [4]byte(responseData[11:15]),
		Response:          responseData[19 : len(responseData)-5],
		ResponseQuantity2: responseData[len(responseData)-5],
		Crc16:             [4]byte(responseData[len(responseData)-4:]),
	}

	result.RawCodecSpecificParam = models.RawCodec13{Timestamp: [4]byte(responseData[15:19])}

	return &result
}

func CommandDataMappingCodec13(responseData []byte) *models.RawCommandMessage {
	if len(responseData) == 0 {
		return nil
	}

	result := models.RawCommandMessage{
		Preamble:         [4]byte(responseData[0:4]),
		DataSize:         [4]byte(responseData[4:8]),
		CodecID:          responseData[8],
		CommandQuantity1: responseData[9],
		Type:             responseData[10],
		CommandSize:      [4]byte(responseData[11:15]),
		Command:          responseData[15 : len(responseData)-5],
		CommandQuantity2: responseData[len(responseData)-5],
		Crc16:            [4]byte(responseData[len(responseData)-4:]),
	}

	return &result
}

/* ---------- Codec14 ---------- */

func ResponseDataMappingCodec14(responseData []byte) *models.RawResponseMessage {
	if len(responseData) == 0 {
		return nil
	}

	result := models.RawResponseMessage{
		Preamble:          [4]byte(responseData[0:4]),
		DataSize:          [4]byte(responseData[4:8]),
		CodecID:           responseData[8],
		ResponseQuantity1: responseData[9],
		Type:              responseData[10],
		ResponseSize:      [4]byte(responseData[11:15]),
		Response:          responseData[23 : len(responseData)-5],
		ResponseQuantity2: responseData[len(responseData)-5],
		Crc16:             [4]byte(responseData[len(responseData)-4:]),
	}

	result.RawCodecSpecificParam = models.RawCodec14{Imei: [8]byte(responseData[15:23])}

	return &result
}
