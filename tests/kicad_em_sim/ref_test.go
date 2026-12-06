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

// read reads each frequency's S11 and S21 of a Touchstone 1.1 two-port
// file in Hz, S, RI (S11 S21 S12 S22 on one line).
func read(t *testing.T, path string) (fs []float64, s11, s21 []complex128) {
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
		fs = append(fs, v[0])
		s11 = append(s11, complex(v[1], v[2]))
		s21 = append(s21, complex(v[3], v[4]))
	}
	if len(fs) == 0 {
		t.Fatalf("%s: no data", path)
	}
	return fs, s11, s21
}

func db(c complex128) float64 { return 20 * math.Log10(cmplx.Abs(c)) }

func TestPairPasses(t *testing.T) {
	fs, s11s, s21s := read(t, filepath.Join(out(t), "pair_ref_sim.s2p"))
	if fs[0] != 1e8 {
		t.Fatalf("first frequency %g Hz, want 100 MHz", fs[0])
	}
	s11, s21 := s11s[0], s21s[0]
	// 16 mm of pair is short against the wavelength at 100 MHz: about 15 nH
	// of loop, some 9 ohm against the ports' 100 in series. A port that
	// floats reflects nearly all of it (S11 near 0 dB) and passes nothing.
	// P2 is D- against D+, the other way round from P1 (D+ against D-), so
	// S21 is about -1. Its sign shows that S keeps the ports as drawn when
	// the simulation turns a box round (sim.py's ordered()).
	if d := db(s21); d < -1 {
		t.Errorf("S21 at 100 MHz is %.2f dB, want above -1 dB", d)
	}
	if d := db(s11); d > -10 {
		t.Errorf("S11 at 100 MHz is %.2f dB, want below -10 dB", d)
	}
	if real(s21) > -0.5 {
		t.Errorf("S21 at 100 MHz is %v, want near -1: the ports are drawn opposite ways", s21)
	}
}

// Passive at every frequency: no more power out than in. A port whose
// impedance were wrong could show more.
func TestPassive(t *testing.T) {
	fs, s11, s21 := read(t, filepath.Join(out(t), "pair_ref_sim.s2p"))
	for k, f := range fs {
		if p := math.Pow(cmplx.Abs(s11[k]), 2) + math.Pow(cmplx.Abs(s21[k]), 2); p > 1.05 {
			t.Errorf("|S11|^2 + |S21|^2 at %g Hz is %.3f, above 1", f, p)
		}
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
