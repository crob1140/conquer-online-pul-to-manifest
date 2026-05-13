package main

import (
	"bufio"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

type AniFile map[string][]string

type PulFile struct {
	Magic   string
	AniPath string
	Rows    uint32
	IDs     []uint16
	Cols    int
}

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintf(os.Stderr, "Usage: %s <root-directory> <pul-path>\n", os.Args[0])
		os.Exit(1)
	}

	rootDir := os.Args[1]
	pulPath := os.Args[2]

	grid, err := BuildDDSGrid(rootDir, pulPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}

	out, err := json.MarshalIndent(grid, "", "  ")
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}

	fmt.Println(string(out))
}

func BuildDDSGrid(rootDir, pulPath string) ([][]string, error) {
	pulFullPath := resolvePath(rootDir, pulPath)

	pul, err := ReadPul(pulFullPath)
	if err != nil {
		return nil, err
	}

	aniFullPath := resolvePath(rootDir, pul.AniPath)

	ani, err := ReadAni(aniFullPath)
	if err != nil {
		return nil, err
	}

	grid := make([][]string, pul.Rows)

	for y := 0; y < int(pul.Rows); y++ {
		grid[y] = make([]string, pul.Cols)

		for x := 0; x < pul.Cols; x++ {
			idx := y*pul.Cols + x
			puzzleID := pul.IDs[idx]
			aniName := fmt.Sprintf("Puzzle%d", puzzleID)

			frames, ok := ani[aniName]
			if !ok || len(frames) == 0 {
				grid[y][x] = fmt.Sprintf("MISSING:%s", aniName)
				continue
			}

			grid[y][x] = normalizeSlash(frames[0])
		}
	}

	return grid, nil
}

func ReadPul(path string) (*PulFile, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var magicBytes [8]byte
	if _, err := io.ReadFull(f, magicBytes[:]); err != nil {
		return nil, err
	}

	magic := cString(magicBytes[:])
	if magic != "PUZZLE2" {
		return nil, fmt.Errorf("unexpected PUL magic %q", magic)
	}

	aniPathBytes := make([]byte, 260)
	if _, err := io.ReadFull(f, aniPathBytes); err != nil {
		return nil, err
	}

	aniPath := cString(aniPathBytes)

	var rows uint32
	if err := binary.Read(f, binary.LittleEndian, &rows); err != nil {
		return nil, err
	}

	remaining, err := io.ReadAll(f)
	if err != nil {
		return nil, err
	}

	if len(remaining)%2 != 0 {
		return nil, fmt.Errorf("invalid PUL body length: %d", len(remaining))
	}

	allIDs := make([]uint16, len(remaining)/2)
	for i := range allIDs {
		allIDs[i] = binary.LittleEndian.Uint16(remaining[i*2 : i*2+2])
	}

	ids := trimTrailingZeroFooter(allIDs)

	if rows == 0 {
		return nil, fmt.Errorf("row count is zero")
	}

	if len(ids)%int(rows) != 0 {
		return nil, fmt.Errorf("cannot infer columns: %d puzzle IDs / %d rows", len(ids), rows)
	}

	cols := len(ids) / int(rows)

	return &PulFile{
		Magic:   magic,
		AniPath: aniPath,
		Rows:    rows,
		IDs:     ids,
		Cols:    cols,
	}, nil
}

func ReadAni(path string) (AniFile, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	result := make(AniFile)
	scanner := bufio.NewScanner(f)

	var currentName string

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())

		if line == "" {
			continue
		}

		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			currentName = strings.TrimSuffix(strings.TrimPrefix(line, "["), "]")
			result[currentName] = []string{}
			continue
		}

		if currentName == "" {
			continue
		}

		if strings.HasPrefix(line, "FrameAmount=") {
			continue
		}

		if strings.HasPrefix(line, "Frame") {
			parts := strings.SplitN(line, "=", 2)
			if len(parts) != 2 {
				continue
			}

			ddsPath := strings.TrimSpace(parts[1])
			result[currentName] = append(result[currentName], ddsPath)
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return result, nil
}

func trimTrailingZeroFooter(ids []uint16) []uint16 {
	if len(ids) >= 4 {
		lastFourAreZero := true
		for _, v := range ids[len(ids)-4:] {
			if v != 0 {
				lastFourAreZero = false
				break
			}
		}

		if lastFourAreZero {
			return ids[:len(ids)-4]
		}
	}

	return ids
}

func resolvePath(rootDir, path string) string {
	path = strings.TrimSpace(path)
	path = strings.ReplaceAll(path, "\\", string(filepath.Separator))
	path = strings.ReplaceAll(path, "/", string(filepath.Separator))

	if filepath.IsAbs(path) {
		return path
	}

	return filepath.Join(rootDir, path)
}

func normalizeSlash(path string) string {
	return strings.ReplaceAll(path, "\\", "/")
}

func cString(b []byte) string {
	for i, v := range b {
		if v == 0 {
			return string(b[:i])
		}
	}

	return string(b)
}