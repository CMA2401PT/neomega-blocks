// Package legacyaux 保存旧版方块物品名称和 aux 到网络哈希的 BDS1 索引。
package legacyaux

import (
	"encoding/binary"
	"fmt"
	"sort"
)

const magic = "BDS1"

type Index map[string][]uint32

func (s Index) Dump() []byte {
	keys := make([]string, 0, len(s))
	for k := range s {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	total := 4 + 4 // magic + count
	for _, k := range keys {
		arr := s[k]
		total += 4 + len(k)     // key len + key bytes
		total += 4 + len(arr)*4 // array len + array values
	}

	out := make([]byte, total)
	off := 0
	copy(out[off:off+4], []byte(magic))
	off += 4
	binary.LittleEndian.PutUint32(out[off:off+4], uint32(len(keys)))
	off += 4

	for _, k := range keys {
		arr := s[k]
		binary.LittleEndian.PutUint32(out[off:off+4], uint32(len(k)))
		off += 4
		copy(out[off:off+len(k)], []byte(k))
		off += len(k)

		binary.LittleEndian.PutUint32(out[off:off+4], uint32(len(arr)))
		off += 4
		for _, v := range arr {
			binary.LittleEndian.PutUint32(out[off:off+4], v)
			off += 4
		}
	}
	return out
}

func Decode(data []byte) (Index, error) {
	if len(data) < 8 {
		return nil, fmt.Errorf("invalid BDS1 index: too short")
	}
	if string(data[:4]) != magic {
		return nil, fmt.Errorf("invalid BDS1 index: bad magic")
	}
	off := 4
	count := int(binary.LittleEndian.Uint32(data[off : off+4]))
	off += 4

	out := make(Index, count)
	for i := 0; i < count; i++ {
		if off+4 > len(data) {
			return nil, fmt.Errorf("invalid BDS1 index: missing key length")
		}
		keyLen := int(binary.LittleEndian.Uint32(data[off : off+4]))
		off += 4
		if keyLen < 0 || off+keyLen > len(data) {
			return nil, fmt.Errorf("invalid BDS1 index: bad key length")
		}
		key := string(data[off : off+keyLen])
		off += keyLen

		if off+4 > len(data) {
			return nil, fmt.Errorf("invalid BDS1 index: missing array length")
		}
		arrLen := int(binary.LittleEndian.Uint32(data[off : off+4]))
		off += 4
		if arrLen < 0 || off+arrLen*4 > len(data) {
			return nil, fmt.Errorf("invalid BDS1 index: bad array length")
		}
		arr := make([]uint32, arrLen)
		for j := 0; j < arrLen; j++ {
			arr[j] = binary.LittleEndian.Uint32(data[off : off+4])
			off += 4
		}
		out[key] = arr
	}
	if off != len(data) {
		return nil, fmt.Errorf("invalid BDS1 index: trailing bytes")
	}
	return out, nil
}
