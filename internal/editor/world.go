package editor

import (
	"bytes"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
)

const maxWorldBytes = 256 << 20

type WorldInfo struct {
	Present     bool    `json:"present"`
	Bytes       int     `json:"bytes"`
	Grid        int     `json:"grid"`
	Bodies      int     `json:"bodies"`
	Chunks      int     `json:"chunks"`
	Stamp       int64   `json:"stamp"`
	Seed        uint64  `json:"seed"`
	TotalVolume float64 `json:"totalVolume"`
	Error       string  `json:"error,omitempty"`
}

// Decode only the header. Never inflate or modify the voxel payload.
func InspectWorld(data []byte, expected json.RawMessage) WorldInfo {
	w := WorldInfo{Present: len(data) > 0, Bytes: len(data)}
	err := func() error {
		expectedStamp, e := number(expected)
		if e != nil || expectedStamp < 0 || expectedStamp > 9007199254740991 || expectedStamp != math.Trunc(expectedStamp) {
			return errors.New("invalid saved world stamp")
		}
		if len(data) == 0 {
			n, e := number(expected)
			if e == nil && n != 0 {
				return errors.New("matching world file is missing")
			}
			return nil
		}
		if len(data) > maxWorldBytes {
			return errors.New("world exceeds the 256 MiB limit")
		}
		r := base64.NewDecoder(base64.StdEncoding, bytes.NewReader(bytes.TrimSpace(data)))
		var prefix [4]byte
		if _, e := io.ReadFull(r, prefix[:]); e != nil {
			return errors.New("world is not valid base64 with a header")
		}
		n := binary.LittleEndian.Uint32(prefix[:])
		if n < 2 || n > 4<<20 {
			return errors.New("unrecognized world header size")
		}
		h := make([]byte, n)
		if _, e := io.ReadFull(r, h); e != nil {
			return errors.New("world header is truncated")
		}
		var header struct {
			Stamp    int64             `json:"stamp"`
			N        int               `json:"n"`
			Seed     uint64            `json:"seed"`
			TotalVol float64           `json:"totalVol"`
			Bodies   []json.RawMessage `json:"bodies"`
			Sizes    []int64           `json:"sizes"`
		}
		if e := json.Unmarshal(h, &header); e != nil {
			return errors.New("unrecognized world header")
		}
		w.Grid = header.N
		w.Bodies = len(header.Bodies)
		w.Chunks = len(header.Sizes)
		w.Stamp = header.Stamp
		w.Seed = header.Seed
		w.TotalVolume = header.TotalVol
		if header.N <= 0 || len(header.Sizes) < 2 {
			return errors.New("world header has no grid or payload sizes")
		}
		var total int64
		for _, size := range header.Sizes {
			if size < 0 || size > maxWorldBytes {
				return errors.New("invalid world payload size")
			}
			total += size
			if total > maxWorldBytes {
				return errors.New("world payload is too large")
			}
		}
		actual, e := io.Copy(io.Discard, r)
		if e != nil || actual != total {
			return errors.New("world payload length or base64 is invalid")
		}
		x, e := number(expected)
		if e != nil || x != float64(header.Stamp) {
			return fmt.Errorf("world stamp does not match the save; restore a matching save/world pair")
		}
		return nil
	}()
	if err != nil {
		w.Error = err.Error()
	}
	return w
}

// The game checks the asteroid seed as well as the world timestamp. An inline
// cloud transfer uses different timestamp rules and must settle before editing.
func InspectSaveWorld(data []byte, d *Document) WorldInfo {
	w := InspectWorld(data, d.Root["world"])
	for _, key := range []string{"inlineAt", "inlineWorld"} {
		if _, ok := d.Root[key]; ok {
			w.Error = "this save contains an inline cloud transfer; let the game and Steam finish syncing, close the game, then reload"
			return w
		}
	}
	if w.Error != "" || !w.Present {
		return w
	}
	raw, ok := d.Value("post.rock.seed")
	if !ok || string(raw) == "null" {
		raw, ok = d.Value("seed")
	}
	if !ok {
		return w
	}
	n, err := number(raw)
	if err != nil || n < 0 || n > 9007199254740991 || n != math.Trunc(n) || uint64(n) != w.Seed {
		w.Error = "world seed does not match the campaign asteroid; restore a matching save/world pair"
	}
	return w
}
