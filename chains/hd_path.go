package chains

import (
	"fmt"
	"strconv"
	"strings"
)

// FirstHardenedChild is BIP32's first hardened child index.
const FirstHardenedChild uint32 = 0x80000000

// DerivationPath is a parsed BIP32/SLIP-0010 derivation path.
type DerivationPath struct {
	Indices    []uint32
	Normalized string
}

// ParseDerivationPath parses a path such as m/44'/60'/0'/0/0.
//
// The path may be absolute ("m/..." or "M/...") or relative ("44'/60'/...").
// Hardened components may use ', h or H. The normalized form always uses "m"
// and "'" for hardened components.
func ParseDerivationPath(input string) (DerivationPath, error) {
	value := strings.TrimSpace(input)
	if value == "" {
		return DerivationPath{Normalized: "m"}, nil
	}

	if value == "m" || value == "M" {
		return DerivationPath{Normalized: "m"}, nil
	}
	if strings.HasPrefix(value, "m/") || strings.HasPrefix(value, "M/") {
		value = value[2:]
	} else if value[0] == 'm' || value[0] == 'M' {
		return DerivationPath{}, fmt.Errorf("invalid derivation path %q", input)
	}

	parts := strings.Split(value, "/")
	indices := make([]uint32, 0, len(parts))
	normalizedParts := make([]string, 0, len(parts))
	for _, part := range parts {
		if part == "" {
			return DerivationPath{}, fmt.Errorf("invalid derivation path %q: empty component", input)
		}

		hardened := false
		switch part[len(part)-1] {
		case '\'', 'h', 'H':
			hardened = true
			part = part[:len(part)-1]
		}
		if part == "" {
			return DerivationPath{}, fmt.Errorf("invalid derivation path %q: empty component", input)
		}

		number, err := strconv.ParseUint(part, 10, 31)
		if err != nil {
			return DerivationPath{}, fmt.Errorf("invalid derivation path component %q", part)
		}
		index := uint32(number)
		if hardened {
			index |= FirstHardenedChild
			normalizedParts = append(normalizedParts, fmt.Sprintf("%d'", number))
		} else {
			normalizedParts = append(normalizedParts, fmt.Sprintf("%d", number))
		}
		indices = append(indices, index)
	}

	return DerivationPath{
		Indices:    indices,
		Normalized: "m/" + strings.Join(normalizedParts, "/"),
	}, nil
}

// String returns the normalized path.
func (p DerivationPath) String() string {
	if p.Normalized != "" {
		return p.Normalized
	}
	if len(p.Indices) == 0 {
		return "m"
	}
	parts := make([]string, 0, len(p.Indices))
	for _, index := range p.Indices {
		if index >= FirstHardenedChild {
			parts = append(parts, fmt.Sprintf("%d'", index-FirstHardenedChild))
		} else {
			parts = append(parts, fmt.Sprintf("%d", index))
		}
	}
	return "m/" + strings.Join(parts, "/")
}

// HardenedPrefix splits the path at the last hardened component. The returned
// prefix includes that component; the remaining path is relative to it.
func (p DerivationPath) HardenedPrefix() (DerivationPath, string) {
	lastHardened := -1
	for i, index := range p.Indices {
		if index >= FirstHardenedChild {
			lastHardened = i
		}
	}

	prefixEnd := lastHardened + 1
	prefix := DerivationPath{
		Indices: append([]uint32(nil), p.Indices[:prefixEnd]...),
	}
	if prefixEnd == 0 {
		prefix.Normalized = "m"
	} else {
		prefix.Normalized = formatPath(prefix.Indices)
	}

	return prefix, formatRelativePath(p.Indices[prefixEnd:])
}

func formatPath(indices []uint32) string {
	if len(indices) == 0 {
		return "m"
	}
	parts := make([]string, 0, len(indices))
	for _, index := range indices {
		if index >= FirstHardenedChild {
			parts = append(parts, fmt.Sprintf("%d'", index-FirstHardenedChild))
		} else {
			parts = append(parts, fmt.Sprintf("%d", index))
		}
	}
	return "m/" + strings.Join(parts, "/")
}

func formatRelativePath(indices []uint32) string {
	parts := make([]string, 0, len(indices))
	for _, index := range indices {
		if index >= FirstHardenedChild {
			parts = append(parts, fmt.Sprintf("%d'", index-FirstHardenedChild))
		} else {
			parts = append(parts, fmt.Sprintf("%d", index))
		}
	}
	return strings.Join(parts, "/")
}
