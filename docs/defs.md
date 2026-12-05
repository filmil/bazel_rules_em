<!-- Generated with Stardoc: http://skydoc.bazel.build -->

Public API of hdlf_rules_em.

Load every rule from this file:

```starlark
load(
    "@hdlf_rules_em//em:defs.bzl",
    "determinism_test",
    "kicad_em_model",
    "kicad_em_sim",
    "kicad_em_test",
    "swap_test",
    "tool_toolchain",
)
```

`kicad_em_model` makes a board's nets an openEMS model, `kicad_em_sim`
solves it (S-parameters, impedance and TDR), and `kicad_em_test` checks the
results against limits, as
https://github.com/filmil/bazel_rules_em/issues/1 lays out. This
file is the only public entry point; everything under `//em/private` may
change without notice.

<a id="kicad_em_model"></a>

## kicad_em_model

<pre>
load("@hdlf_rules_em//em:defs.bzl", "kicad_em_model")

kicad_em_model(<a href="#kicad_em_model-name">name</a>, <a href="#kicad_em_model-copper_thickness">copper_thickness</a>, <a href="#kicad_em_model-dielectrics">dielectrics</a>, <a href="#kicad_em_model-nets">nets</a>, <a href="#kicad_em_model-pcb">pcb</a>, <a href="#kicad_em_model-ports">ports</a>, <a href="#kicad_em_model-px_per_mm">px_per_mm</a>)
</pre>

A board's nets as an openEMS model, built from the board's copper.

```starlark
kicad_em_model(
    name = "usb_model",
    pcb = ":pcb",                      # a .kicad_pcb
    nets = ["USB_DP", "USB_DM", "GND"],
    ports = {"P1": "J1.A6", "P2": "J1.A7", "P3": "U1.17", "P4": "U1.18"},
    copper_thickness = "0.035",        # mm, each copper layer
    dielectrics = ["1.51mm 4.5 0.02"], # top first: thickness, epsilon_r, loss tangent
)
```

It writes:

* `<name>.json`: the model. Each net's copper (tracks, arcs, pads and
  filled zones, each a polygon on its layer), its plated holes (vias and
  through-hole pads), the ports, and the stackup with each layer's Z.
  The frame is mm: X as KiCad's, Y up (KiCad's Y negated), Z up from the
  bottom copper's bottom face. Numbers have 6 decimals.
* `<name>.csx/model.xml`: the model's geometry as CSXCAD XML, for
  kicad_em_sim and for viewing in AppCSXCAD. Each dielectric is a material
  box over the outline's box (an inner copper layer's slab is the
  dielectric above it where it has no copper), and each net is a metal
  named `net:<net>`: its shapes extruded through their layer, its holes as
  barrels of the drill's size. The ports are not in it: kicad_em_sim sets
  them up from the JSON. The loss tangent needs a frequency, so
  kicad_em_sim applies it too.
* `<name>.png`: a picture from the top. Top copper is red, bottom copper
  blue (purple where both), inner copper green, holes dark, and ports amber
  rings.

The geometry comes from the `.kicad_pcb` itself, not from its Gerbers (as
gerber2ems does). The board file keeps each shape's net, so the model
names its nets and ports by the board's own names, and a port is a pad
by reference (`J1.A6`). Pads are drawn from their shape: circle, rect,
oval, roundrect, and custom (its anchor and its polygon, circle and
rectangle primitives; a chamfered pad fails). A via's pads are drawn on
each layer it joins, and an oval drill is a slot. Only the nets in `nets`
are in the model, so give the reference net (such as `GND`) too. A zone
saved without its fill fails: fill the zones in KiCad first. The board's
outline is the box of its Edge.Cuts items, footprints' included.

The board's file has no stackup unless KiCad's board setup gave it one,
so it is given here, one dielectric per gap between copper layers. The
model's thickness is the copper and dielectrics added up; the board's own
`(general (thickness))` is in the JSON beside it.

It runs no solver: the geometry is written by CSXCAD on the openEMS
toolchain, and nothing is solved. The same board gives the same bytes.

**ATTRIBUTES**


| Name  | Description | Type | Mandatory | Default |
| :------------- | :------------- | :------------- | :------------- | :------------- |
| <a id="kicad_em_model-name"></a>name |  A unique name for this target.   | <a href="https://bazel.build/concepts/labels#target-names">Name</a> | required |  |
| <a id="kicad_em_model-copper_thickness"></a>copper_thickness |  Each copper layer's thickness, in mm: `"0.035"` or `"0.035mm"`. The default is 1 oz copper.   | String | optional |  `"0.035"`  |
| <a id="kicad_em_model-dielectrics"></a>dielectrics |  The dielectric layers, top first, one per gap between copper layers: `"<thickness>mm <epsilon_r> <loss tangent>"`, such as `"1.51mm 4.5 0.02"`.   | List of strings | required |  |
| <a id="kicad_em_model-nets"></a>nets |  The nets to model, by the board's names. The reference net (`GND`) too.   | List of strings | required |  |
| <a id="kicad_em_model-pcb"></a>pcb |  The board: a `.kicad_pcb` (KiCad 7 to 9).   | <a href="https://bazel.build/concepts/labels">Label</a> | required |  |
| <a id="kicad_em_model-ports"></a>ports |  Ports: a name to a pad, `REF.PAD`, such as `{"P1": "J1.A6"}`. Each pad's net must be one of `nets`, and its name its own (a pad name that several pads share fails). A through-hole pad's port is on its first layer; `REF.PAD@B.Cu` puts it on another. `REF.PAD:REF.PAD`, such as `"U4.4:U4.2"`, names a reference pad too: on another of `nets`, on the port's layer, at least 0.2 mm away. A layer goes before the colon (`REF.PAD@B.Cu:REF.PAD`). The port then runs from its pad to that pad, as a probe with a ground lead, not to the copper under it: for a board with no plane under the pad (`kicad_em_sim` says how).   | <a href="https://bazel.build/rules/lib/core/dict">Dictionary: String -> String</a> | optional |  `{}`  |
| <a id="kicad_em_model-px_per_mm"></a>px_per_mm |  The picture's pixels per mm: 1 to 100.   | Integer | optional |  `20`  |


<a id="kicad_em_sim"></a>

## kicad_em_sim

<pre>
load("@hdlf_rules_em//em:defs.bzl", "kicad_em_sim")

kicad_em_sim(<a href="#kicad_em_sim-name">name</a>, <a href="#kicad_em_sim-air_mm">air_mm</a>, <a href="#kicad_em_sim-f_start">f_start</a>, <a href="#kicad_em_sim-f_stop">f_stop</a>, <a href="#kicad_em_sim-mesh_mm">mesh_mm</a>, <a href="#kicad_em_sim-model">model</a>, <a href="#kicad_em_sim-points">points</a>, <a href="#kicad_em_sim-steps">steps</a>, <a href="#kicad_em_sim-threads">threads</a>, <a href="#kicad_em_sim-z0">z0</a>)
</pre>

Solves a kicad_em_model with openEMS: S-parameters, impedance and TDR.

```starlark
kicad_em_sim(
    name = "usb_sim",
    model = ":usb_model",  # kicad_em_model, with ports
    f_start = "100MHz",
    f_stop = "6GHz",
    tags = ["fdtd"],
)
```

It writes a directory `<name>/`:

* `<name>.s<N>p`: the S-parameters of the model's N ports, Touchstone 1.1
  (Hz, S, real and imaginary, R `z0`), the ports in name order;
* `s_params.png`: |S| in dB of every pair;
* `impedance.png`: each port's input impedance, real and imaginary;
* `tdr.png`: each port's TDR impedance, from its S11: the reflection of a
  step whose rise time, about 1 / `f_stop`, the report gives, over the time
  each run simulated. A feature whose delay is not well above that rise
  time reads closer to the ports' impedance than it is: a 16 mm line of
  about 145 ohm reads about 115 ohm with a 161 ps step, and a 30 mm one of
  about 128 ohm reads 125 ohm with a 97 ps step. Raise `f_stop` to see
  shorter features;
* `tdr.tsv`: the same TDR as a table, for plotting elsewhere: `t_ps`, the
  time in ps, then `Z_<port>`, each port's impedance in ohm, not clipped
  (an open end reads thousands of ohm), up to the time the runs simulated
  (each takes `steps`, so all ports share the times);
* `report.md`: the setup, the mesh, S at the band's ends and middle, and
  each port's lowest and highest TDR impedance.

Each port is a lumped port of `z0` from its pad to the nearest copper layer,
going away from the pad's layer, with modelled copper under the pad: that
copper is the reference, so model it, such as `GND`. If no layer has, the
port ends on the adjacent layer, and the report says so, and the port
floats: it reflects nearly everything. A port whose pad has no plane under
it can name a reference pad instead (`kicad_em_model`'s `"U4.4:U4.2"`).
It then lies on its pad's layer, along the longer of X and Y between the
two pads (X if equal), and spans only the gap: from where its pad's copper
ends to where the reference pad's starts. If that straight line never
meets the reference pad's copper, the port stops short of it and a lead of
metal, the port's width, runs on to the reference pad, as a probe's ground
lead would; the lead's inductance is in the result. The port's gap may
cross no copper, the lead none but the reference pad's net's, and no two
ports or leads may overlap: each fails. Every port is excited once, in its own run, so N
ports take N runs. The copper is drawn as sheets of no thickness, so the
mesh needs no cells as thin as the copper. The mesh has lines at each
copper shape's edges and centre, and is at most `mesh_mm`. `air_mm` of air
lies around the board, and its outer 8 cells absorb (PML), so it must be at
least 8 `mesh_mm`. Each run takes exactly `steps` time steps (the report
gives the time they simulate; frequencies below 1 / that time are not
resolved, and the report says so): openEMS
checks its own end criterion at wall-clock intervals, so stopping on it
would make the result depend on the machine's speed. Give enough steps for
the pulse to leave the board (the report of a run with more steps shows
whether the S-parameters still move). The dielectric's loss tangent is
applied at the band's centre, as a conductivity (openEMS's simple
materials have no other loss): loss is about right there, overstated
below it, and the dielectric conducts at DC, so planes separated only by
it are joined by a resistance they do not have. For the low end of the
band, or for return paths through plane capacitance, give a loss tangent
of 0.

openEMS runs its multithreaded engine with `threads` threads, so the same
model gives the same bytes. FDTD is slow: tag the target `fdtd`, and keep
its mesh and `steps` small in tests.

**ATTRIBUTES**


| Name  | Description | Type | Mandatory | Default |
| :------------- | :------------- | :------------- | :------------- | :------------- |
| <a id="kicad_em_sim-name"></a>name |  A unique name for this target.   | <a href="https://bazel.build/concepts/labels#target-names">Name</a> | required |  |
| <a id="kicad_em_sim-air_mm"></a>air_mm |  The air around the board, in mm: at least 8 `mesh_mm`, the absorbing boundary's cells, and better 16, so the boundary is clear of the board's fields.   | String | optional |  `"4"`  |
| <a id="kicad_em_sim-f_start"></a>f_start |  The band's start: a number and Hz, kHz, MHz or GHz.   | String | optional |  `"100MHz"`  |
| <a id="kicad_em_sim-f_stop"></a>f_stop |  The band's end, which also sets the excitation's width and the TDR's rise time.   | String | optional |  `"6GHz"`  |
| <a id="kicad_em_sim-mesh_mm"></a>mesh_mm |  The largest mesh cell, in mm. Finer is slower and closer.   | String | optional |  `"0.25"`  |
| <a id="kicad_em_sim-model"></a>model |  The model (`kicad_em_model`), with ports.   | <a href="https://bazel.build/concepts/labels">Label</a> | required |  |
| <a id="kicad_em_sim-points"></a>points |  The number of frequencies in the band, for the Touchstone file and the plots.   | Integer | optional |  `101`  |
| <a id="kicad_em_sim-steps"></a>steps |  The time steps of each run, exactly: 100 or more.   | Integer | optional |  `20000`  |
| <a id="kicad_em_sim-threads"></a>threads |  openEMS's thread count, fixed.   | Integer | optional |  `2`  |
| <a id="kicad_em_sim-z0"></a>z0 |  The ports' reference impedance, in ohm.   | String | optional |  `"50"`  |


<a id="kicad_em_test"></a>

## kicad_em_test

<pre>
load("@hdlf_rules_em//em:defs.bzl", "kicad_em_test")

kicad_em_test(<a href="#kicad_em_test-name">name</a>, <a href="#kicad_em_test-expect_fail">expect_fail</a>, <a href="#kicad_em_test-limits">limits</a>, <a href="#kicad_em_test-sim">sim</a>)
</pre>

Checks a kicad_em_sim's S-parameters against limits, and fails on a violation.

```starlark
kicad_em_test(
    name = "usb_em_test",
    size = "small",
    sim = ":usb_sim",           # kicad_em_sim
    limits = "usb_limits.json",
    tags = ["fdtd"],            # it reads a solve
)
```

The limits file holds a list of named checks. Ports are the model's port
names; a pair is (positive, negative) at the same end of the line:

```json
{"checks": [
  {"name": "usb_diff_impedance", "kind": "impedance", "pair": ["P1", "P2"],
   "from_ps": 150, "to_ps": 400, "min_ohm": 76.5, "max_ohm": 103.5},
  {"name": "dp_impedance", "kind": "impedance", "port": "P1",
   "from_ps": 150, "to_ps": 400, "min_ohm": 40, "max_ohm": 60},
  {"name": "usb_loss", "kind": "insertion_loss",
   "from_pair": ["P1", "P2"], "to_pair": ["P3", "P4"], "up_to": "1GHz", "max_db": 1.0},
  {"name": "dp_loss", "kind": "insertion_loss", "from": "P1", "to": "P3",
   "up_to": "1GHz", "max_db": 1.0},
  {"name": "usb_return", "kind": "return_loss", "pair": ["P1", "P2"],
   "up_to": "1GHz", "min_db": 10},
  {"name": "usb_skew", "kind": "skew", "positive": ["P1", "P3"],
   "negative": ["P2", "P4"], "max_ps": 10}
]}
```

* `impedance`: the TDR's impedance, single-ended for a `port`, or
  differential for a `pair` (from Sdd11, against twice the ports' z0), must
  stay from `min_ohm` to `max_ohm` from `from_ps` to `to_ps`. The TDR is
  kicad_em_sim's: a Hann-windowed step over the band, rise about 1 /
  f_stop, so a feature shorter than that reads closer to the ports'
  impedance than it is. It needs the band's grid to start at its step
  (such as f_start 10MHz, f_stop 10GHz, points 1000), and fails otherwise.
* `insertion_loss`: the loss from `from` to `to`, or Sdd from `from_pair`
  to `to_pair`, at its worst up to `up_to` (the whole band if left out),
  must be at most `max_db`.
* `return_loss`: the loss of the reflection at a `port`, or Sdd11 of a
  `pair`, at its worst up to `up_to` (the whole band if left out), must be
  at least `min_db`.
* `skew`: the arrivals of a step through the `positive` and `negative`
  lines, each (near port, far port), at a quarter of its DC value, must
  differ by at most `max_ps`. The arrival is timed on the first edge,
  before reflections come back; a mismatched line's first edge rises to
  only 1 - G^2 of the DC value, and a quarter is reached by a line of up to
  14 times the ports' impedance. Lines of different impedance cross the
  quarter at different points of their edges, so compare like lines. It
  uses the whole band, and the grid rule of `impedance`.

Losses are magnitudes in dB: `max_db` and `min_db` are 0 or more. `up_to`
is a number and Hz, kHz, MHz or GHz, within the band. Each kind takes only
its own fields, and a check that sets another, or two that exclude each
other, fails.

The test prints a table of each check, what it measured, its limit and
its result, and writes it as `report.md` in its undeclared outputs.

`expect_fail` names the checks that this board must fail: a known-bad
board, which proves that the checks catch what they are for. The test then
fails if one of those passes, or if any other check fails.

The test reads a solve, so tag it `fdtd`, as its kicad_em_sim is.

**ATTRIBUTES**


| Name  | Description | Type | Mandatory | Default |
| :------------- | :------------- | :------------- | :------------- | :------------- |
| <a id="kicad_em_test-name"></a>name |  A unique name for this target.   | <a href="https://bazel.build/concepts/labels#target-names">Name</a> | required |  |
| <a id="kicad_em_test-expect_fail"></a>expect_fail |  The checks this board must fail (a known-bad board); empty for a good one.   | List of strings | optional |  `[]`  |
| <a id="kicad_em_test-limits"></a>limits |  The limits: a JSON file of named checks.   | <a href="https://bazel.build/concepts/labels">Label</a> | required |  |
| <a id="kicad_em_test-sim"></a>sim |  The simulation (`kicad_em_sim`).   | <a href="https://bazel.build/concepts/labels">Label</a> | required |  |


<a id="tool_toolchain"></a>

## tool_toolchain

<pre>
load("@hdlf_rules_em//em:defs.bzl", "tool_toolchain")

tool_toolchain(<a href="#tool_toolchain-name">name</a>, <a href="#tool_toolchain-tools">tools</a>)
</pre>

A toolchain that offers tools by name, for `run_tool`.

Example, a toolchain for a tool of your own:

```starlark
tool_toolchain(
    name = "my_tool_impl",
    tools = {"//third_party/my_tool": "my_tool"},
)

toolchain(
    name = "my_tool",
    toolchain = ":my_tool_impl",
    toolchain_type = "//my:toolchain_type",
)
```

**ATTRIBUTES**


| Name  | Description | Type | Mandatory | Default |
| :------------- | :------------- | :------------- | :------------- | :------------- |
| <a id="tool_toolchain-name"></a>name |  A unique name for this target.   | <a href="https://bazel.build/concepts/labels#target-names">Name</a> | required |  |
| <a id="tool_toolchain-tools"></a>tools |  Executable targets, each mapped to the name rules use for it.   | <a href="https://bazel.build/rules/lib/core/dict">Dictionary: Label -> String</a> | required |  |


<a id="determinism_test"></a>

## determinism_test

<pre>
load("@hdlf_rules_em//em:defs.bzl", "determinism_test")

determinism_test(<a href="#determinism_test-name">name</a>, <a href="#determinism_test-target">target</a>, <a href="#determinism_test-kwargs">**kwargs</a>)
</pre>

Checks that two builds of `target` give byte-identical outputs.

The target is built twice in one build, under two configurations that
differ only in a setting no rule reads, so every action runs twice.
The test compares the SHA-256 of every output file, directories walked,
and fails on any difference (spec D1).

Two runs in the same second can hide a time stamp with a one-second
resolution, so pair this with a header scan where a format has one. CI
also builds every determinism_test target in two fresh output bases and
compares the results.

Example:

```starlark
determinism_test(
    name = "microstrip_model_determinism_test",
    target = ":microstrip_model",
)
```


**PARAMETERS**


| Name  | Description | Default Value |
| :------------- | :------------- | :------------- |
| <a id="determinism_test-name"></a>name |  the test's name.   |  none |
| <a id="determinism_test-target"></a>target |  the target whose outputs must not change between builds.   |  none |
| <a id="determinism_test-kwargs"></a>kwargs |  common test attributes, such as `size` and `tags`.   |  none |


<a id="swap_test"></a>

## swap_test

<pre>
load("@hdlf_rules_em//em:defs.bzl", "swap_test")

swap_test(<a href="#swap_test-name">name</a>, <a href="#swap_test-targets">targets</a>, <a href="#swap_test-kwargs">**kwargs</a>)
</pre>

Builds targets with every tool swapped for a stub, and checks them.

The targets are built with `--@hdlf_rules_em//em/toolchains:use_stub`,
so each tool toolchain that honors the flag resolves to the stub tool.
The stub writes a record into every output, files and directories
alike. The test fails if any output file of the targets lacks the
record: some action made it without a toolchain tool.

Example:

```starlark
swap_test(
    name = "swap_test",
    targets = [":microstrip_model", ":microstrip_sim"],
)
```


**PARAMETERS**


| Name  | Description | Default Value |
| :------------- | :------------- | :------------- |
| <a id="swap_test-name"></a>name |  the test's name.   |  none |
| <a id="swap_test-targets"></a>targets |  targets whose outputs must all come from the stub.   |  none |
| <a id="swap_test-kwargs"></a>kwargs |  common test attributes, such as `size` and `tags`.   |  none |


