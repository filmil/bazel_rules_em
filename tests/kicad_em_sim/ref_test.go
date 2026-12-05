// SPDX-License-Identifier: Apache-2.0

// Package ref_test reads kicad_em_sim's outputs for the fixture's D+ and
// D- with no GND, each port against a reference pad: the ports must not
// float.
package ref_test

import (
	"bufio"
	"flag"
	"math"
	"math/cmplx"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/bazelbuild/rules_go/go/runfiles"
)

var dir = flag.String("dir", "", "kicad_em_sim's output directory, as a runfiles path")

func out(t *testing.T) string {
	t.Helper()
	p, err := runfiles.Rlocation(*dir)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// first reads the first frequency's S11 and S21 of a Touchstone 1.1
// two-port file in Hz, S, RI (S11 S21 S12 S22 on one line).
func first(t *testing.T, path string) (f float64, s11, s21 complex128) {
	t.Helper()
	file, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	sc := bufio.NewScanner(file)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "!") || strings.HasPrefix(line, "#") {
			continue
		}
		var v []float64
		for _, x := range strings.Fields(line) {
			n, err := strconv.ParseFloat(x, 64)
			if err != nil {
				t.Fatalf("%q: %v", line, err)
			}
			v = append(v, n)
		}
		if len(v) != 9 {
			t.Fatalf("%q: %d numbers, want 9", line, len(v))
		}
		return v[0], complex(v[1], v[2]), complex(v[3], v[4])
	}
	t.Fatalf("%s: no data", path)
	return
}

func db(c complex128) float64 { return 20 * math.Log10(cmplx.Abs(c)) }

func TestPairPasses(t *testing.T) {
	f, s11, s21 := first(t, filepath.Join(out(t), "pair_ref_sim.s2p"))
	if f != 1e8 {
		t.Fatalf("first frequency %g Hz, want 100 MHz", f)
	}
	// 16 mm of pair is short against the wavelength at 100 MHz: about 15 nH
	// of loop, some 9 ohm against the ports' 100 in series. A port that
	// floats reflects nearly all of it (S11 near 0 dB) and passes nothing.
	if d := db(s21); d < -1 {
		t.Errorf("S21 at 100 MHz is %.2f dB, want above -1 dB", d)
	}
	if d := db(s11); d > -10 {
		t.Errorf("S11 at 100 MHz is %.2f dB, want below -10 dB", d)
	}
}

func TestNoFloatingPort(t *testing.T) {
	md, err := os.ReadFile(filepath.Join(out(t), "report.md"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(md), "no modelled copper under") {
		t.Errorf("report.md says a port has nothing under it:\n%s", md)
	}
}
