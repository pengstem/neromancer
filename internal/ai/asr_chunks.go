package ai

import (
	"context"
	"encoding/binary"
	"fmt"
	"os"

	"github.com/pengstem/neromancer/internal/domain"
)

const asrChunkMaxSeconds = 110

// TranscribeChunks turns one audio file into time-ordered text.
// A long recording is sent in pieces. The stored file is not cut.
func (c *Client) TranscribeChunks(ctx context.Context, audioPath string) ([]domain.TranscriptChunk, int, error) {
	data, err := os.ReadFile(audioPath)
	if err != nil {
		return nil, 0, fmt.Errorf("读取录音文件失败: %w", err)
	}
	rate, pcm, pcmErr := parsePCM16MonoWav(data)
	if pcmErr != nil {
		if len(data) > maxASRBytes {
			return nil, 0, fmt.Errorf("这段录音太长了，而且不是可以分段转写的 wav")
		}
		res, err := c.TranscribeAudio(ctx, audioPath)
		if err != nil {
			return nil, 0, err
		}
		if res.Text == "" {
			return nil, res.DurationMs, fmt.Errorf("这段录音没有听出字")
		}
		return []domain.TranscriptChunk{{StartMs: 0, Text: res.Text}}, res.DurationMs, nil
	}

	pieceBytes := rate * asrChunkMaxSeconds * 2
	if maxPiece := 7 * 1024 * 1024; pieceBytes > maxPiece {
		pieceBytes = maxPiece
	}
	if pieceBytes%2 == 1 {
		pieceBytes--
	}
	if pieceBytes < 2 {
		pieceBytes = 2
	}

	var chunks []domain.TranscriptChunk
	totalMs := len(pcm) / 2 * 1000 / rate
	for at := 0; at < len(pcm); {
		end := at + pieceBytes
		if end > len(pcm) {
			end = len(pcm)
		}
		if (end-at)%2 == 1 {
			end--
		}
		wav := encodePCM16Wav(rate, pcm[at:end])
		tmp, err := os.CreateTemp("", "neromancer-asr-*.wav")
		if err != nil {
			return nil, 0, err
		}
		tmpPath := tmp.Name()
		_, werr := tmp.Write(wav)
		cerr := tmp.Close()
		if werr != nil || cerr != nil {
			_ = os.Remove(tmpPath)
			if werr != nil {
				return nil, 0, werr
			}
			return nil, 0, cerr
		}
		res, terr := c.TranscribeAudio(ctx, tmpPath)
		_ = os.Remove(tmpPath)
		if terr != nil {
			return nil, 0, terr
		}
		startMs := at / 2 * 1000 / rate
		if res.Text != "" {
			chunks = append(chunks, domain.TranscriptChunk{StartMs: startMs, Text: res.Text})
		}
		at = end
	}
	if len(chunks) == 0 {
		return nil, totalMs, fmt.Errorf("这段录音没有听出字")
	}
	return chunks, totalMs, nil
}

func parsePCM16MonoWav(data []byte) (sampleRate int, pcm []byte, err error) {
	if len(data) < 12 || string(data[0:4]) != "RIFF" || string(data[8:12]) != "WAVE" {
		return 0, nil, fmt.Errorf("不是 wav")
	}
	off := 12
	var rate, format, channels, bits int
	var foundFmt, foundData bool
	for off+8 <= len(data) {
		id := string(data[off : off+4])
		size := int(binary.LittleEndian.Uint32(data[off+4 : off+8]))
		off += 8
		if size < 0 || off+size > len(data) {
			return 0, nil, fmt.Errorf("wav 不完整")
		}
		chunk := data[off : off+size]
		switch id {
		case "fmt ":
			if len(chunk) < 16 {
				return 0, nil, fmt.Errorf("wav 不完整")
			}
			format = int(binary.LittleEndian.Uint16(chunk[0:2]))
			channels = int(binary.LittleEndian.Uint16(chunk[2:4]))
			rate = int(binary.LittleEndian.Uint32(chunk[4:8]))
			bits = int(binary.LittleEndian.Uint16(chunk[14:16]))
			foundFmt = true
		case "data":
			pcm = append([]byte(nil), chunk...)
			foundData = true
		}
		off += size
		if size%2 == 1 {
			off++
		}
	}
	if !foundFmt || !foundData || format != 1 || channels != 1 || bits != 16 || rate <= 0 {
		return 0, nil, fmt.Errorf("这段录音不是 16 位单声道 wav")
	}
	return rate, pcm, nil
}

func encodePCM16Wav(sampleRate int, pcm []byte) []byte {
	if len(pcm)%2 == 1 {
		pcm = pcm[:len(pcm)-1]
	}
	out := make([]byte, 44+len(pcm))
	copy(out[0:4], "RIFF")
	binary.LittleEndian.PutUint32(out[4:8], uint32(36+len(pcm)))
	copy(out[8:12], "WAVE")
	copy(out[12:16], "fmt ")
	binary.LittleEndian.PutUint32(out[16:20], 16)
	binary.LittleEndian.PutUint16(out[20:22], 1)
	binary.LittleEndian.PutUint16(out[22:24], 1)
	binary.LittleEndian.PutUint32(out[24:28], uint32(sampleRate))
	binary.LittleEndian.PutUint32(out[28:32], uint32(sampleRate*2))
	binary.LittleEndian.PutUint16(out[32:34], 2)
	binary.LittleEndian.PutUint16(out[34:36], 16)
	copy(out[36:40], "data")
	binary.LittleEndian.PutUint32(out[40:44], uint32(len(pcm)))
	copy(out[44:], pcm)
	return out
}
