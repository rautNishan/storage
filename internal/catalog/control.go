package catalog

import (
	"encoding/binary"
	"errors"
	"fmt"
	"hash/crc32"
	"os"
	"path/filepath"
)

// pg_control: a tiny cluster-wide file in global/.
//
// On-disk layout (16 bytes, little-endian):
//
//	magic   uint32  identifies the file as ours
//	version uint32  on-disk format version
//	nextOid uint32  next OID to hand out
//	crc     uint32  CRC-32 of the first 12 bytes, catches corruption
const (
	controlFileName = "pg_control"
	controlMagic    = 0x53544F52 // "STOR"
	controlSize     = 16

	ControlVersion uint32 = 1
)

type ControlFile struct {
	Version uint32
	NextOid uint32
}

func controlPath(dataDir string) string {
	return filepath.Join(dataDir, "global", controlFileName)
}

func (cf ControlFile) encode() []byte {
	buf := make([]byte, 0, controlSize)
	buf = binary.LittleEndian.AppendUint32(buf, controlMagic)
	buf = binary.LittleEndian.AppendUint32(buf, cf.Version)
	buf = binary.LittleEndian.AppendUint32(buf, cf.NextOid)
	return binary.LittleEndian.AppendUint32(buf, crc32.ChecksumIEEE(buf))
}

// writeControlFile replaces pg_control atomically: write a temp file, fsync it,
// then rename it over the old one. A crash leaves either the old file or the
// new one, never a half-written one.
func writeControlFile(dataDir string, cf ControlFile) error {
	final := controlPath(dataDir)
	tmp := final + ".tmp"

	f, err := os.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	if _, err := f.Write(cf.encode()); err != nil {
		f.Close()
		return err
	}
	if err := f.Sync(); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	return os.Rename(tmp, final)
}

var ErrBadControlFile = errors.New("invalid pg_control file")

func readControlFile(dataDir string) (ControlFile, error) {
	fmt.Printf("Inside read control file\n")
	data, err := os.ReadFile(controlPath(dataDir))
	if err != nil {
		fmt.Printf("This is error: %v\n", err)
		return ControlFile{}, err // caller checks fs.ErrNotExist
	}
	fmt.Printf("This is data: %v\n", data)
	if len(data) != controlSize {
		return ControlFile{}, fmt.Errorf("%w: size %d, want %d", ErrBadControlFile, len(data), controlSize)
	}
	if binary.LittleEndian.Uint32(data[0:4]) != controlMagic {
		return ControlFile{}, fmt.Errorf("%w: bad magic", ErrBadControlFile)
	}
	if got, want := binary.LittleEndian.Uint32(data[12:16]), crc32.ChecksumIEEE(data[:12]); got != want {
		return ControlFile{}, fmt.Errorf("%w: checksum mismatch", ErrBadControlFile)
	}
	cf := ControlFile{
		Version: binary.LittleEndian.Uint32(data[4:8]),
		NextOid: binary.LittleEndian.Uint32(data[8:12]),
	}
	if cf.Version != ControlVersion {
		return ControlFile{}, fmt.Errorf("%w: format version %d, this build supports %d", ErrBadControlFile, cf.Version, ControlVersion)
	}
	return cf, nil
}
