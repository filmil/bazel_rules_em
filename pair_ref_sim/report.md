# pair_ref_sim

openEMS FDTD, 2 ports, each excited in turn; copper as sheets.

* Band: 0.1 to 6 GHz, 21 points.
* Mesh: 335750 cells, at most 0.25 mm; 3 mm of air, its outer 8 cells an absorbing boundary (PML).
* Each run takes 14000 time steps.
* Ports: lumped, 50 ohm, from the pad to the nearest copper layer with copper under it.
* TDR: a step of 161 ps rise time (10 to 90 %), over the 2263 ps each run simulated.
* Below 442 MHz (1 / the 2263 ps each run simulated), S comes from a record too short to resolve it: give more steps to trust the band's low end.

| Port | Pad | Net | Layer |
|---|---|---|---|
| P1 | J1.1 | D+ | F.Cu |
| P2 | R1.2 | D+ | F.Cu |

## S-parameters (dB)

| | 0.1 GHz | 3.05 GHz | 6 GHz |
|---|---:|---:|---:|
| SP1,P1 | -20.04 | -1.29 | -10.46 |
| SP2,P1 | -0.09 | -6.21 | -0.69 |
| SP1,P2 | -0.09 | -6.21 | -0.69 |
| SP2,P2 | -20.04 | -1.29 | -10.54 |

## TDR impedance

| Port | min (ohm) | max (ohm) |
|---|---:|---:|
| P1 | 49.7 | 154.7 |
| P2 | 49.7 | 154.9 |

![S-parameters](s_params.png)

![Input impedance](impedance.png)

![TDR](tdr.png)
