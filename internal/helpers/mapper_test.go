package helpers

import (
	"encoding/binary"
	"encoding/hex"
	"testing"

	"github.com/rojack96/gonika/codec/constant"
	"github.com/rojack96/gonika/models"
)

func TestUdpDataMappingTeltonikaExample(t *testing.T) {
	const raw = "003DCAFE0105000F33353230393330383634303336353508010000016B4F815B30010000000000000000000000000000000103021503010101425DBC000001"

	data, err := hex.DecodeString(raw)
	if err != nil {
		t.Fatalf("decode fixture: %v", err)
	}

	packet := UdpDataMapping(data)
	if packet == nil {
		t.Fatal("UdpDataMapping returned nil")
	}

	if got, want := packet.UdpChannelHeader.Length, [2]byte{0x00, 0x3D}; got != want {
		t.Errorf("Length = %X, want %X", got, want)
	}
	if got, want := packet.UdpChannelHeader.PacketID, [2]byte{0xCA, 0xFE}; got != want {
		t.Errorf("PacketID = %X, want %X", got, want)
	}
	if got, want := packet.UdpChannelHeader.NotUsableByte, byte(0x01); got != want {
		t.Errorf("NotUsableByte = %X, want %X", got, want)
	}
	if got, want := packet.UdpAvlPacketHeader.AvlPacketID, byte(0x05); got != want {
		t.Errorf("AvlPacketID = %X, want %X", got, want)
	}
	if got, want := packet.UdpAvlPacketHeader.ImeiLength, [2]byte{0x00, 0x0F}; got != want {
		t.Errorf("ImeiLength = %X, want %X", got, want)
	}
	if got, want := string(packet.UdpAvlPacketHeader.Imei[:]), "352093086403655"; got != want {
		t.Errorf("IMEI = %q, want %q", got, want)
	}
	if got, want := packet.AvlDataArray.CodecID, byte(constant.Codec8); got != want {
		t.Errorf("CodecID = %X, want %X", got, want)
	}
	if got, want := packet.AvlDataArray.NumberOfData1, byte(1); got != want {
		t.Errorf("NumberOfData1 = %d, want %d", got, want)
	}
	if got, want := packet.AvlDataArray.NumberOfData2, byte(1); got != want {
		t.Errorf("NumberOfData2 = %d, want %d", got, want)
	}
}

func TestMergeDataUDPSetsDatagramLength(t *testing.T) {
	packet := models.AvlDataPacketByteUDP{
		UdpChannelHeader: models.UdpChannelHeader{PacketID: [2]byte{0xCA, 0xFE}, NotUsableByte: 0x01},
		UdpAvlPacketHeader: models.UdpAvlPacketHeader{
			AvlPacketID: 0x05,
			ImeiLength:  [2]byte{0x00, 0x0F},
			Imei:        [15]byte{'3', '5', '2', '0', '9', '3', '0', '8', '6', '4', '0', '3', '6', '5', '5'},
		},
		AvlDataArray: models.AvlDataArray{CodecID: constant.Codec8, NumberOfData1: 1, NumberOfData2: 1},
	}

	data := NewBuilders().MergeDataUDP(packet)
	if got, want := binary.BigEndian.Uint16(data[:2]), uint16(len(data)-2); got != want {
		t.Fatalf("UDP length = %d, want %d", got, want)
	}
}
