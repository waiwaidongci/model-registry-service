package domain

import (
	"fmt"
	"strconv"
	"strings"
)

type SemVer struct {
	Major int
	Minor int
	Patch int
	Pre   string
}

func ParseSemVer(s string) (SemVer, error) {
	s = strings.TrimPrefix(strings.TrimSpace(s), "v")
	main := s
	if i := strings.IndexByte(s, '-'); i >= 0 {
		main = s[:i]
	}
	p := strings.Split(main, ".")
	if len(p) != 3 {
		return SemVer{}, fmt.Errorf("semantic version requires major.minor.patch")
	}
	nums := make([]int, 3)
	for i, x := range p {
		n, e := strconv.Atoi(x)
		if e != nil || n < 0 {
			return SemVer{}, fmt.Errorf("invalid semantic version %q", s)
		}
		nums[i] = n
	}
	pre := ""
	if i := strings.IndexByte(s, '-'); i >= 0 {
		pre = s[i+1:]
		if pre == "" {
			return SemVer{}, fmt.Errorf("empty prerelease")
		}
	}
	return SemVer{Major: nums[0], Minor: nums[1], Patch: nums[2], Pre: pre}, nil
}
func (v SemVer) String() string {
	base := fmt.Sprintf("%d.%d.%d", v.Major, v.Minor, v.Patch)
	if v.Pre != "" {
		return base + "-" + v.Pre
	}
	return base
}
func (v SemVer) Compare(o SemVer) int {
	if v.Major != o.Major {
		if v.Major < o.Major {
			return -1
		}
		return 1
	}
	if v.Minor != o.Minor {
		if v.Minor < o.Minor {
			return -1
		}
		return 1
	}
	if v.Patch != o.Patch {
		if v.Patch < o.Patch {
			return -1
		}
		return 1
	}
	if v.Pre == o.Pre {
		return 0
	}
	if v.Pre == "" {
		return 1
	}
	if o.Pre == "" {
		return -1
	}
	if v.Pre < o.Pre {
		return -1
	}
	return 1
}
func (v SemVer) Compatible(o SemVer) bool { return v.Major == o.Major && v.Compare(o) <= 0 }
func NextPatch(s string) (string, error) {
	v, e := ParseSemVer(s)
	if e != nil {
		return "", e
	}
	v.Patch++
	v.Pre = ""
	return v.String(), nil
}
func NextMinor(s string) (string, error) {
	v, e := ParseSemVer(s)
	if e != nil {
		return "", e
	}
	v.Minor++
	v.Patch = 0
	v.Pre = ""
	return v.String(), nil
}
func NextMajor(s string) (string, error) {
	v, e := ParseSemVer(s)
	if e != nil {
		return "", e
	}
	v.Major++
	v.Minor = 0
	v.Patch = 0
	v.Pre = ""
	return v.String(), nil
}
