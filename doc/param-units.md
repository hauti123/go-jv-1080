# Parameter units (issue #23)

Which unit to render below each knob (in the gap between the left and right
scale-end ticks). Sources analyzed: `doc/param-docs.md`,
`doc/patch-edit-mode.md` (owner's-manual transcription),
`doc/jv-1080-midi.md` (*1-3-1 patch common, *1-3-2 patch tone and the
abbreviation lists *A/*B/*C/*D/*M/*P/*R/*RP/*S/*V), `doc/efx-effect-guide.md`,
`internal/jv1080/params.go`, `internal/jv1080/paramnames.go`,
`internal/jv1080/efx.go` (EFXParamKind).

Conventions:

- Parameter keys use the `patch/temp/...` form; `tone/1` is the template for
|  |  |  |  | destination enum; knob (knobWithNames)                   |
  abbreviate the per-controller/per-slot expansions.
- **Wire** = raw SysEx byte value(s) as in *1-3-1 / *1-3-2.
- **Display** = what the knob readout (or the device screen) shows.
- **Unit** = unit shown below the knob:
  - a unit name = known from the docs (see Notes),
  - `?` = display is not the plain wire value (or a unit would make sense) but
    no unit is documented — **to be filled in**,
  - `—` = no unit makes sense (enums like OFF/HOLD, note names, pan positions,
    plain counters).

## Patch common (`patch/temp/common/...`)

| Parameter                                      | Wire             | Display                 | Unit         | Notes                                                                                                                  |
| ---------------------------------------------- | ---------------- | ----------------------- | ------------ | ---------------------------------------------------------------------------------------------------------------------- |
| patch/temp/common/name                         | 32–127 (ASCII)   | 12-char text            | —            | patch name                                                                                                             |
| patch/temp/common/efxtype                      | 0–39             | EFX type name           | —            | enum (0–39)                                                                                                            |
| patch/temp/common/efxprm1..12                  | 0–127            | each slot: per EFX type | per EFX type | dB, %, Hz, ms, cent, st, deg, balance or enum — see EFXParamKind in internal/jv1080/efx.go and doc/efx-effect-guide.md |
| patch/temp/common/efxout                       | 0–2              | MIX / OUT1 / OUT2       | —            | enum                                                                                                                   |
| patch/temp/common/efxlevel                     | 0–127            | 0–127                   | ?            | level (e.g. %?)                                                                                                        |
| patch/temp/common/efxchorus                    | 0–127            | 0–127                   | ?            | send level (e.g. %?)                                                                                                   |
| patch/temp/common/efxreverb                    | 0–127            | 0–127                   | ?            | send level (e.g. %?)                                                                                                   |
| patch/temp/common/efxctrl1src, efxctrl2src     | 0–10             | *S names                | —            | control source enum                                                                                                    |
| patch/temp/common/efxctrl1depth, efxctrl2depth | 0–126            | −63..+63                | ?            | depth of the controlled EFX param                                                                                      |
| patch/temp/common/choruslevel                  | 0–127            | 0–127                   | ?            | level (e.g. %?)                                                                                                        |
| patch/temp/common/chorusrate                   | 0–127            | 0–127                   | ?            | rate (Hz?)                                                                                                             |
| patch/temp/common/chorusdepth                  | 0–127            | 0–127                   | ?            | depth (%?)                                                                                                             |
| patch/temp/common/choruspredelay               | 0–127            | 0–127                   | ?            | pre-delay time (ms?)                                                                                                   |
| patch/temp/common/chorusfeedback               | 0–127            | 0–127                   | ?            | feedback (%?)                                                                                                          |
| patch/temp/common/chorusout                    | 0–2              | MIX / REV / MIX+REV     | —            | enum                                                                                                                   |
| patch/temp/common/reverbtype                   | 0–7              | *R names                | —            | enum                                                                                                                   |
| patch/temp/common/reverblevel                  | 0–127            | 0–127                   | ?            | level (e.g. %?)                                                                                                        |
| patch/temp/common/reverbtime                   | 0–127            | 0–127                   | ?            | time (ms?)                                                                                                             |
| patch/temp/common/hfdamp                       | 0–17             | 200..8000 / BYPASS      | Hz           | known: *D list = cutoff frequencies in Hz (jv-1080-midi.md); renders as a knob (knobWithNames), not a dropdown         |
| patch/temp/common/reverbfeedback               | 0–127            | 0–127                   | ?            | feedback (%?)                                                                                                          |
| patch/temp/common/tempo                        | 20–250 (2 bytes) | 20–250                  | bpm          | known: "20 to 250 bpm" (patch-edit-mode.md)                                                                            |
| patch/temp/common/level                        | 0–127            | 0–127                   | ?            | level (e.g. %?)                                                                                                        |
| patch/temp/common/pan                          | 0–127            | L64..C..63R             | —            | pan position, no unit                                                                                                  |
| patch/temp/common/analogfeel                   | 0–127            | 0–127                   | ?            | depth (%?)                                                                                                             |
| patch/temp/common/bendup                       | 0–12             | 0..12                   | st           | known: semitones ("in semitone increments", patch-edit-mode.md)                                                        |
| patch/temp/common/benddown                     | 0–48             | 0..−48                  | st           | known: semitones (patch-edit-mode.md)                                                                                  |
| patch/temp/common/assign                       | 0–1              | SOLO / POLY             | —            | enum                                                                                                                   |
| patch/temp/common/legato                       | 0–1              | OFF / ON                | —            | enum                                                                                                                   |
| patch/temp/common/portamento                   | 0–1              | OFF / ON                | —            | enum                                                                                                                   |
| patch/temp/common/portmode                     | 0–1              | NORMAL / LEGATO         | —            | enum                                                                                                                   |
| patch/temp/common/porttype                     | 0–1              | RATE / TIME             | —            | enum                                                                                                                   |
| patch/temp/common/portstart                    | 0–1              | PITCH / NOTE            | —            | enum                                                                                                                   |
| patch/temp/common/porttime                     | 0–127            | 0–127                   | ?            | time (ms?)                                                                                                             |
| patch/temp/common/ctrl2src, ctrl3src           | 0–15             | *P names                | —            | control source enum                                                                                                    |
| patch/temp/common/efxhold, ctrl1..3hold        | 0–2              | OFF / HOLD / PEAK       | —            | enum                                                                                                                   |
| patch/temp/common/velrange                     | 0–1              | OFF / ON                | —            | enum                                                                                                                   |
| patch/temp/common/octave                       | 0–6              | −3..+3                  | oct          | known: octaves ("one-octave steps", patch-edit-mode.md)                                                                |
| patch/temp/common/stretch                      | 0–3              | OFF / 1 / 2 / 3         | —            | enum                                                                                                                   |
| patch/temp/common/priority                     | 0–1              | LAST / LOUDEST          | —            | enum                                                                                                                   |
| patch/temp/common/struct12, struct34           | 0–9              | 1..10                   | —            | structure type number                                                                                                  |
| patch/temp/common/booster12, booster34         | 0–3              | 0 / +6 / +12 / +18      | dB           | known: booster gain in dB (GUI boosterKnobFormat renders dB)                                                           |

## Patch tone (`patch/temp/tone/1/...`, template for tones 1–4)

| Parameter                                            | Wire            | Display                           | Unit | Notes                                                    |
| ---------------------------------------------------- | --------------- | --------------------------------- | ---- | -------------------------------------------------------- |
| patch/temp/tone/1/switch                             | 0–1             | OFF / ON                          | —    | enum                                                     |
| patch/temp/tone/1/group                              | 0–2             | INT / PCM / EXP                   | —    | enum                                                     |
| patch/temp/tone/1/groupid                            | 0–127           | 0–127                             | —    | wave group ID                                            |
| patch/temp/tone/1/number                             | 0–254 (2 bytes) | 1–255                             | —    | wave number                                              |
| patch/temp/tone/1/gain                               | 0–3             | −6 / 0 / +6 / +12                 | dB   | known: "displayed in decibels (dB)" (patch-edit-mode.md) |
| patch/temp/tone/1/fxmswitch                          | 0–1             | OFF / ON                          | —    | enum                                                     |
| patch/temp/tone/1/fxmcolor                           | 0–3             | 1–4                               | —    | enum                                                     |
| patch/temp/tone/1/fxmdepth                           | 0–15            | 1–16                              | ?    | depth (%?); knob (knobWithNames)                         |
| patch/temp/tone/1/delaymode                          | 0–6             | *M names                          | —    | enum                                                     |
| patch/temp/tone/1/delaytime                          | 0–127           | 0–127 (0–880 note display)        | ?    | time (ms?); clock-sync shows note value                  |
| patch/temp/tone/1/velfade                            | 0–127           | 0–127                             | ?    | fade width (%?)                                          |
| patch/temp/tone/1/vellower, velupper                 | 1–127           | 1–127                             | —    | velocity value, no unit                                  |
| patch/temp/tone/1/keylower, keyupper                 | 0–127           | C-1..G9                           | —    | note names; knob (knobWithNames)                         |
| patch/temp/tone/1/redamper, rxvolume, rxhold, rxbend | 0–1             | OFF / ON                          | —    | enum                                                     |
| patch/temp/tone/1/rxpan                              | 0–2             | OFF / CONTINUOUS / KEY-ON         | —    | enum                                                     |
| patch/temp/tone/1/ctrl1..3/dst1..4                   | 0–18            | *C names                          | —    | destination enum                                         |
| patch/temp/tone/1/ctrl1..3/dep1..4                   | 0–126           | −63..+63                          | ?    | depth of the destination param                           |
| patch/temp/tone/1/lfo1..2/wave                       | 0–7             | wave names                        | —    | enum                                                     |
| patch/temp/tone/1/lfo1..2/keytrig                    | 0–1             | OFF / ON                          | —    | enum                                                     |
| patch/temp/tone/1/lfo1..2/rate                       | 0–127           | 0–127 (0–880 note display)        | ?    | rate (Hz?); clock-sync shows note value                  |
| patch/temp/tone/1/lfo1..2/offset                     | 0–4             | −100 / −50 / 0 / +50 / +100       | ?    | level offset (%?)                                        |
| patch/temp/tone/1/lfo1..2/delay                      | 0–127           | 0–127                             | ?    | time (ms?)                                               |
| patch/temp/tone/1/lfo1..2/fade                       | 0–3             | fade mode names                   | —    | enum                                                     |
| patch/temp/tone/1/lfo1..2/fadetime                   | 0–127           | 0–127                             | ?    | time (ms?)                                               |
| patch/temp/tone/1/lfo1..2/sync                       | 0–2             | OFF / CLOCK / TAP                 | —    | enum                                                     |
| patch/temp/tone/1/lfo1..2/pitch                      | 0–126           | −63..+63                          | ?    | LFO pitch depth (st?)                                    |
| patch/temp/tone/1/lfo1..2/filter                     | 0–126           | −63..+63                          | ?    | LFO filter depth                                         |
| patch/temp/tone/1/lfo1..2/amp                        | 0–126           | −63..+63                          | ?    | LFO amp depth                                            |
| patch/temp/tone/1/lfo1..2/pan                        | 0–126           | L63..63R                          | —    | pan depth, pan-style display                             |
| patch/temp/tone/1/pitch/coarse                       | 0–96            | −48..+48                          | st   | known: semitones ("four octaves in semitone steps")      |
| patch/temp/tone/1/pitch/fine                         | 0–100           | −50..+50                          | cent | known: cents ("increments of one cent")                  |
| patch/temp/tone/1/pitch/random                       | 0–30            | 0..1200 (*RP)                     | cent | known: "hundredths of a half-step" = cents               |
| patch/temp/tone/1/pitch/keyfollow                    | 0–15            | *A: −100..+200                    | ?    | key follow (%?)                                          |
| patch/temp/tone/1/pitch/depth                        | 0–24            | −12..+12                          | ?    | env depth (st?)                                          |
| patch/temp/tone/1/pitch/velsense                     | 0–125           | *V: −100..+150                    | %    | known: *V = "−100 … +150 %" (jv-1080-midi.md)            |
| patch/temp/tone/1/pitch/vt1, vt4, envkeyfollow       | 0–14            | *B: −100..+100                    | ?    | %? (like *V)                                             |
| patch/temp/tone/1/pitch/t1..4                        | 0–127           | 0–127                             | ?    | time (ms?)                                               |
| patch/temp/tone/1/pitch/l1..4                        | 0–126           | −63..+63                          | ?    | env level                                                |
| patch/temp/tone/1/tvf/filtertype                     | 0–4             | OFF / LPF / BPF / HPF / PKG       | —    | enum                                                     |
| patch/temp/tone/1/tvf/cutoff                         | 0–127           | 0–127                             | ?    | cutoff frequency (Hz?)                                   |
| patch/temp/tone/1/tvf/cutoffkeyfollow                | 0–15            | *A: −100..+200                    | ?    | key follow (%?)                                          |
| patch/temp/tone/1/tvf/resonance                      | 0–127           | 0–127                             | ?    | resonance (%?)                                           |
| patch/temp/tone/1/tvf/velres                         | 0–125           | *V: −100..+150                    | %    | known: *V = %                                            |
| patch/temp/tone/1/tvf/envdepth                       | 0–126           | −63..+63                          | ?    | filter env depth                                         |
| patch/temp/tone/1/tvf/velcurve                       | 0–6             | 1–7                               | —    | curve number                                             |
| patch/temp/tone/1/tvf/velsens                        | 0–125           | *V: −100..+150                    | %    | known: *V = %                                            |
| patch/temp/tone/1/tvf/vt1, vt4, envkeyfollow         | 0–14            | *B: −100..+100                    | ?    | %? (like *V)                                             |
| patch/temp/tone/1/tvf/t1..4                          | 0–127           | 0–127                             | ?    | time (ms?)                                               |
| patch/temp/tone/1/tvf/l1..4                          | 0–127           | 0–127                             | ?    | env level                                                |
| patch/temp/tone/1/tva/level                          | 0–127           | 0–127                             | ?    | level (%?)                                               |
| patch/temp/tone/1/tva/biasdir                        | 0–3             | LOWER / UPPER / LOWER&UPPER / ALL | —    | enum                                                     |
| patch/temp/tone/1/tva/biaspoint                      | 0–127           | C-1..G9                           | —    | note names, no unit                                      |
| patch/temp/tone/1/tva/bias                           | 0–14            | *B: −100..+100                    | ?    | bias level (%?)                                          |
| patch/temp/tone/1/tva/envcurve                       | 0–6             | 1–7                               | —    | curve number                                             |
| patch/temp/tone/1/tva/envvel                         | 0–125           | *V: −100..+150                    | %    | known: *V = %                                            |
| patch/temp/tone/1/tva/vt1, vt4, envkeyfollow         | 0–14            | *B: −100..+100                    | ?    | %? (like *V)                                             |
| patch/temp/tone/1/tva/pan                            | 0–127           | L64..C..63R                       | —    | pan position, no unit                                    |
| patch/temp/tone/1/tva/pankeyfollow                   | 0–14            | *B: −100..+100                    | ?    | key follow (%?)                                          |
| patch/temp/tone/1/tva/randompan                      | 0–63            | 0–63                              | ?    | pan range                                                |
| patch/temp/tone/1/tva/altpan                         | 1–127           | L63..63R                          | —    | pan, no unit                                             |
| patch/temp/tone/1/tva/t1..4                          | 0–127           | 0–127                             | ?    | time (ms?)                                               |
| patch/temp/tone/1/tva/l1..3                          | 0–127           | 0–127                             | ?    | env level                                                |
| patch/temp/tone/1/efx/output                         | 0–3             | MIX / EFX / OUTPUT1 / OUTPUT2     | —    | enum                                                     |
| patch/temp/tone/1/efx/outputlevel                    | 0–127           | 0–127                             | ?    | level (%?)                                               |
| patch/temp/tone/1/efx/chorus                         | 0–127           | 0–127                             | ?    | send level (%?)                                          |
| patch/temp/tone/1/efx/reverb                         | 0–127           | 0–127                             | ?    | send level (%?)                                          |

## Open units to fill in (`?` rows above)

Candidates by theme, please fill in the Unit column on disk:

- levels / send levels (`level`, `efxlevel`, `choruslevel`, `reverblevel`,
  `efxchorus`, `efxreverb`, `tone/1/tva/level`, `tone/1/efx/outputlevel`,
  `tone/1/efx/chorus`, `tone/1/efx/reverb`): %?
- times (`porttime`, `choruspredelay`, `reverbtime`, `tone/1/delaytime`,
  `lfo1..2/delay`, `lfo1..2/fadetime`, `pitch/t1..4`, `tvf/t1..4`,
  `tva/t1..4`): ms?
- rates (`chorusrate`, `lfo1..2/rate`): Hz?
- feedback / depths (`chorusfeedback`, `reverbfeedback`, `velfade`,
  `analogfeel`, `fxmdepth`, `tvf/resonance`, `efxctrl1..2depth`,
  `ctrl1..3/dep1..4`, `lfo1..2/pitch|filter|amp`, `tvf/envdepth`,
  `pitch/depth`, `pitch/l1..4`, `tvf/l1..4`, `tva/l1..3`,
  `tva/randompan`): %? or destination-dependent
- keyfollow / velocity-time / bias / offset lists (*A, *B, *V-like):
  `pitch/keyfollow`, `tvf/cutoffkeyfollow`, `tva/pankeyfollow`,
  `lfo1..2/offset`, `pitch|tvf|tva/vt1, vt4, envkeyfollow`, `tva/bias`: %?
- frequencies (`tvf/cutoff`): Hz?

EFX parameter slots (`common/efxprm1..12`) already have known per-EFX-type
units in code (`EFXParamKind` in `internal/jv1080/efx.go`: dB, %, Hz, ms,
cent, st, deg, balance, enum).
