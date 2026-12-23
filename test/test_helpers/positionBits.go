package test_helpers

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"math"
	"sort"

	"github.com/Tariomka/hommoe_custom_templates/internal/helpers/data"
)

// PositionBits returns the IEEE 754 bit patterns of both components, so an exact
// comparison also tells +0 from -0, which plain equality does not.
func PositionBits(position data.Vec2[float64]) [2]uint64 {
	return [2]uint64{math.Float64bits(position.X), math.Float64bits(position.Y)}
}

// PositionBitsByName maps every named position to its bit patterns.
func PositionBitsByName(positions map[string]data.Vec2[float64]) map[string][2]uint64 {
	patterns := make(map[string][2]uint64, len(positions))
	for name, position := range positions {
		patterns[name] = PositionBits(position)
	}

	return patterns
}

// PositionFingerprint hashes the names and exact bit patterns of the positions in
// name order, which pins a whole figure in one recorded value.
func PositionFingerprint(positions map[string]data.Vec2[float64]) string {
	names := make([]string, 0, len(positions))
	for name := range positions {
		names = append(names, name)
	}
	sort.Strings(names)

	hasher := sha256.New()
	component := make([]byte, 8)
	for _, name := range names {
		hasher.Write([]byte(name))
		for _, pattern := range PositionBits(positions[name]) {
			binary.BigEndian.PutUint64(component, pattern)
			hasher.Write(component)
		}
	}

	return hex.EncodeToString(hasher.Sum(nil))
}
