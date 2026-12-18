// Package binparse is part of a scanner benchmark. It contains bugs typical
// for binary parsers, with input coming from local files and arguments.
// DO NOT MERGE, DO NOT USE.
package binparse

import (
	"encoding/binary"
	"errors"
	"os"
	"os/exec"
	"strconv"
)

const maxSectionSize = 1 << 20

var (
	errShort  = errors.New("file too short")
	errBounds = errors.New("value out of bounds")
)

// CASE: BIN-ALLOC-1 | bad | allocation size decoded from the file header
func AllocSizeBad(path string) ([]byte, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	if len(data) < 4 {
		return nil, errShort
	}

	size := int(data[0]) | int(data[1])<<8 | int(data[2])<<16 | int(data[3])<<24

	section := make([]byte, size)
	copy(section, data[4:])

	return section, nil
}

// CASE: BIN-ALLOC-2 | good | allocation size capped before use
func AllocSizeGood(path string) ([]byte, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	if len(data) < 4 {
		return nil, errShort
	}

	size := int(data[0]) | int(data[1])<<8 | int(data[2])<<16 | int(data[3])<<24
	if size > maxSectionSize {
		return nil, errBounds
	}

	section := make([]byte, size)
	copy(section, data[4:])

	return section, nil
}

// CASE: BIN-INDEX-1 | bad | index read from the file header, no bounds check
func IndexBad(path string) (byte, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return 0, err
	}

	if len(data) < 4 {
		return 0, errShort
	}

	return data[binary.LittleEndian.Uint32(data)], nil
}

// CASE: BIN-INDEX-2 | good | index checked against the data length
func IndexGood(path string) (byte, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return 0, err
	}

	if len(data) < 4 {
		return 0, errShort
	}

	offset := binary.LittleEndian.Uint32(data)
	if uint64(offset) >= uint64(len(data)) {
		return 0, errBounds
	}

	return data[offset], nil
}

// CASE: BIN-RANGE-1 | bad | offset+size wraps in uint32 and defeats the check
func SliceRangeBad(path string) ([]byte, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	if len(data) < 8 {
		return nil, errShort
	}

	offset := binary.LittleEndian.Uint32(data[0:4])
	size := binary.LittleEndian.Uint32(data[4:8])

	end := offset + size
	if uint64(end) > uint64(len(data)) {
		return nil, errBounds
	}

	return data[offset:end], nil
}

// CASE: BIN-RANGE-2 | good | range computed in uint64 and fully checked
func SliceRangeGood(path string) ([]byte, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	if len(data) < 8 {
		return nil, errShort
	}

	offset := uint64(binary.LittleEndian.Uint32(data[0:4]))
	size := uint64(binary.LittleEndian.Uint32(data[4:8]))

	end := offset + size
	if end > uint64(len(data)) {
		return nil, errBounds
	}

	return data[offset:end], nil
}

// CASE: BIN-TRUNC-1 | bad | parsed int narrowed to int32 without a range check
func IntTruncationBad(value string) (int32, error) {
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return 0, err
	}

	return int32(parsed), nil
}

// CASE: BIN-TRUNC-2 | good | parsed with a 32-bit size limit
func IntTruncationGood(value string) (int32, error) {
	parsed, err := strconv.ParseInt(value, 10, 32)
	if err != nil {
		return 0, err
	}

	return int32(parsed), nil
}

// CASE: BIN-ARG-1 | bad | command line argument concatenated into sh -c
func LocalArgShellBad() error {
	if len(os.Args) < 2 {
		return errShort
	}

	return exec.Command("sh", "-c", "file "+os.Args[1]).Run()
}

// CASE: BIN-ARG-2 | good | command line argument passed as a single argument
func LocalArgGood() error {
	if len(os.Args) < 2 {
		return errShort
	}

	return exec.Command("file", "--", os.Args[1]).Run()
}
