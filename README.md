# Gonika

Gonika is a Go library for encoding and decoding AVL (Automatic Vehicle Location) data packets and GPRS messages (Teltonika-style). It supports multiple device codecs and provides typed models and parsers for TCP and UDP variants.

## Features

- Decode Device Data Sending packets: Codec 8, 8e, 16
- Encode Device Data Sending packets: Codec 8, 8e, 16
- Decode GPRS commands with Codec 12 and responses with Codec 12, 13, 14
- Build GPRS command packets with Codec 12, 13, 14
- Separate parsing for TCP and UDP channels
- Typed output models and flat representations for easy consumption
- Modular parser utilities to handle big-endian binary fields

## Installation

Requires Go 1.22 or later.

Install with:

```bash
go get github.com/rojack96/gonika
```

Or add the module to your project's `go.mod` and run `go build`.

## Quick Start

### Decode an AVL packet

`NewDecoder` accepts either a byte slice or a hexadecimal string and selects the
correct decoder from the codec ID contained in the packet:

```go
package main

import (
    "fmt"
    cdc "github.com/rojack96/gonika/codec"
)

func main() {
    const raw = "000000000000003608010000016B40D8EA30010000000000000000000000000000000105021503010101425E0F01F10000601A014E0000000000000000010000C7CF"

    decoder, err := cdc.NewDecoder(raw)
    if err != nil {
        panic(err)
    }

    // Full and flat representations of a TCP packet
    avl := decoder.DecodeTCP()
    flat := decoder.DecodeTCPflat()

    fmt.Println(avl, flat)
}
```

For UDP packets, use `DecodeUDP()` or `DecodeUDPflat()` on the decoder. The UDP
channel header and AVL payload follow the
[Teltonika Codec specification](https://wiki.teltonika-gps.com/view/Codec#Codec_8_protocol_sending_over_UDP).

### Encode an AVL packet

Create an encoder with `NewEncoder`, passing the codec ID, then provide one or
more AVL records:

```go
package main

import (
    "encoding/hex"
    "fmt"

    cdc "github.com/rojack96/gonika/codec"
    "github.com/rojack96/gonika/codec/constant"
    "github.com/rojack96/gonika/models"
)

func main() {
    records := []models.AvlDataArrayEncoder{
        {
            AvlDataEncoder: models.Codec8Encoder{
                OneByte: map[uint8]uint8{
                    1: 1,
                },
            },
            GpsElementEncoder: models.GpsElementEncoder{
                Latitude:   "40.85130713602579",
                Longitude:  "14.269259004134728",
                Altitude:   21,
                Angle:      180,
                Satellites: 9,
                Speed:      42,
            },
        },
    }

    encoder, err := cdc.NewEncoder(constant.Codec8)
    if err != nil {
        panic(err)
    }

    packet, err := encoder.EncodeTCP(records)
    if err != nil {
        panic(err)
    }

    fmt.Println(hex.EncodeToString(packet))
}
```

For UDP, use:

```go
packet, err := encoder.EncodeUDP("333536333037303432343431303133", records)
```

The IMEI passed to `EncodeUDP` is its hexadecimal ASCII representation. The
concrete model assigned to `AvlDataEncoder` must match the codec selected in
`NewEncoder`: `Codec8Encoder`, `Codec8ExtEncoder`, or `Codec16Encoder`.

### GPRS messages

`NewGprsMessageEncoder` selects the GPRS codec, but its current `GprsEncoder`
interface does not expose `SetCommand`. Calling `Encode` immediately after the
factory therefore creates a packet with an empty command.

To encode a command, use the codec-specific constructor until command assignment
is added to the high-level interface:

```go
import gprs "github.com/rojack96/gonika/codec/gprs_message"

gprsEncoder := gprs.NewCodec12Encoder()
gprsEncoder.SetCommand("getinfo")
commandPacket := gprsEncoder.Encode()
```

To decode a GPRS packet, use the separate decoder factory:

```go
gprsDecoder, err := cdc.GprsMessageDecoderFactory(rawGprsPacket)
if err != nil {
    panic(err)
}

response := gprsDecoder.DecodeResponse()
```

## Project Layout

- `codec/` — main factories, decoders and parsers
  - `device_data_sending/` — codec_8, codec_8ext, codec_16 implementations
  - `gprs_message/` — codec_12, codec_13 and codec_14 implementations
- `models/` — public and raw packet models
- `internal/helpers/` — shared builders, mappers and data transformations
- `internal/parsers/` — base parser utilities
- `cmd/example/` — small manual example runner

## Testing & Development

Run tests and build locally:

```bash
go test ./...
go test -race ./...
go build ./...
go run ./cmd/example
```

## Contributing

Issues and pull requests are welcome. Please keep changes focused and include tests for new behavior.

## License

See the `LICENSE` file in the repository root.
