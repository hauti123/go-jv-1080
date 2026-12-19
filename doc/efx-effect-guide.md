# Roland JV-1080 — EFX Effect Guide
## Transkription der Seiten 84–99 des Owner's Manual — Kapitel 5: „Multi-Effector EFX"

**Quelle:** JV-1080_OM.pdf (Bildschirm-Scan), Seiten 84–99 — Kapitel 5 „Multi-Effector EFX", Abschnitt „1. EFX Effect Types": alle 40 EFX-Typen mit sämtlichen Parametern, Wertebereichen und Beschreibungen. Die Kurztitelseite S. 83 ist als Kontext vorangestellt (1).

**Zur Qualität der Vorlage:** Der Scan wurde per automatischer Texterkennung gelesen. Die meisten Seiten sind gut lesbar; auf S. 87–88 hat die Erkennung die Parameter-Klammern teils als HTML-artige Konstrukte fehlinterpretiert (z. B. `<attack> … </attack>`, `<pre bly="">`), auf S. 92 wurden die gedruckten Notensymbole als unleserliche Formeln erkannt, und S. 90 ist im Scan stark unvollständig (das Ende von STEP-FLANGER und der Anfang von STEREO-DELAY fehlen). Fehlende bzw. rekonstruierte Stellen sind mit **(1)–(9)** markiert; Auflösung am Ende des Dokuments. Rekonstruktion und Gegenprüfung erfolgten über eine Roland-seitig verifizierte, parametergenaue Karte der 40 JV-EFX-Typen (sigma/integral, „foreign-fx-map", gegen Rolands eigene Konvertierungen bestätigt) sowie über die identische EFX-Sektion des Schwestermodells JV-1010.

**Konventionen:**

- Parameter in der Notation des Originals: **`<Abkürzung>` Vollname — Wertebereich**.
- Stern vor dem Parameter (z. B. **`*<Drive>`**) = Parameter ist über EFX Control Source (S. 46) in Echtzeit von außen steuerbar.
- Schrittweiten-Unterteilungen als Aufzählung, wie im Original eingerückt.
- Abbildungen der Vorlage als kurze Beschreibung in Klammern; bei STEREO-DELAY und den Stereopositionen des QUADRUPLE-TAP-DELAY als ASCII-Diagramm.
- Alles grundsätzlich wie gedruckt transkribiert; sichere OCR-Fehler stillschweigend korrigiert, unsichere Stellen mit (n) markiert.

---

## Seite 83 — Kapiteltitelseite (Kontext)

# Chapter 5 — Multi-Effector EFX

The EFX is a multi-effects processor offering 40 types of effects. Combinations of effects and the sequence of the routes taken by their signals are predetermined for each effect type.

Some of the parameters described in this chapter are marked with an asterisk ("*") to the left. This asterisk means that the parameter can be controlled by EFX Control Source (p. 46).

---

## Seite 84 — STEREO-EQ · OVERDRIVE · DISTORTION

# 1. EFX Effect Types

The EFX has the 40 effect types described below.

Some of the effects types are compounds in which two kinds of effects are linked together.

### ■ 1: STEREO-EQ (Stereo Equalizer)

This is the Stereo Equalizer, which adjusts the sound quality for bass, midrange, and treble.

*(Abbildung: Signalfluss L/R durch Low-Shelving, zweifache Peaking-Bandpassfilter und High-Shelving zum Ausgang.)*

**`<LowFreq>` Low Frequency — 200 Hz/400 Hz**

This sets the reference frequency for emphasizing bass sound quality.

**`<LowGain>` Low Gain — -15 dB to +15 dB**

This sets the bass sound quality. A larger positive value results in greater emphasis of the lower band.

**`<Hi Freq>` High Frequency — 4 kHz/8 kHz**

This sets the reference frequency for emphasizing treble sound quality.

**`<Hi Gain>` High Gain — -15 dB to +15 dB**

This sets the treble sound quality. A larger positive value results in greater emphasis of the higher band.

**`<P1 Freq>` Peaking 1 Frequency — 200/250/315/400/500/630/800/1000/1250/1600/2000/2500/3150/4000/5000/6300/8000 (200 Hz to 8 kHz)**

This sets the reference frequency for when emphasizing the sound quality of a specific frequency band.

**`<P1 Q>` Peaking 1 Q — 0.5/1.0/2.0/4.0/9.0 (3)**

This determines the bandwidth for the reference frequency set with Peaking 1 Frequency.

A larger value gives a greater width for the band emphasized with Peaking 1 Gain.

**`<P1 Gain>` Peaking 1 Gain — -15 dB to +15 dB**

This sets the sound quality for a specific frequency band. A larger positive value results in greater emphasis for the frequency band set with Peaking 1 Frequency and Peaking 1 Q.

**`<P2 Freq>` Peaking 2 Frequency — 200/250/315/400/500/630/800/1000/1250/1600/2000/2500/3150/4000/5000/6300/8000 (200 Hz to 8 kHz)**

This sets the reference frequency for when emphasizing the sound quality of a specific frequency band.

**`<P2 Q>` Peaking 2 Q — 0.5/1.0/2.0/4.0/9.0 (3)**

This determines the bandwidth for the reference frequency set with Peaking 2 Frequency.

A larger value gives a greater width for the band emphasized with Peaking 2 Gain.

**`<P2 Gain>` Peaking 2 Gain — -15 dB to +15 dB**

This sets the sound quality for a specific frequency band. A larger positive value results in greater emphasis for the frequency band set with Peaking 2 Frequency and Peaking 2 Q.

**`*<Level>` Output Level — 0 to 127**

This sets the overall level for the effect sound.

### ■ 2: OVERDRIVE

This produces natural distortion like what you can get from a vacuum-tube amp.

*(Abbildung: Signalfluss Original → Overdrive → EQ → Pan → Ausgang.)*

**`*<Drive>` Drive — 0 to 127**

This sets the strength of the sound distortion.

**`<Level>` Output Level — 0 to 127**

This sets the overall level for the effect sound.

* Increasing the value for Drive also causes the overall volume to rise. It may be helpful to use Output Level to adjust for the difference in volume between when Overdrive is applied and when it is not applied.

**`<LowGain>` Low Gain — -15 dB to +15 dB**

This sets the bass sound quality. A larger positive value results in greater emphasis of the lower band.

**`<Hi Gain>` High Gain — -15 dB to +15 dB**

This sets the treble sound quality. A larger positive value results in greater emphasis of the higher band.

**`<Amp Type>` Amp Type — SMALL/BUILT-IN/2-STACK/3-STACK**

This simulates the characteristics of a guitar amp.

- SMALL: This simulates a compact amp.
- BUILT-IN: This simulates a built-in amp.
- 2-STACK: This simulates a large two-stack amp.
- 3-STACK: This simulates a large three-stack amp.

**`*<Pan>` Output Pan — L64 to 0 to 63R**

This sets the stereo position where the effect sound is output. L64 is leftmost, 0 is centered, and 63R is rightmost.

### ■ 3: DISTORTION

This increases odd harmonics to add strong distortion to the original sound.

*(Abbildung: Signalfluss Original → Distortion → EQ → Pan → Ausgang.)*

**`*<Drive>` Drive — 0 to 127**

This sets the strength of the sound distortion.

**`<Level>` Output Level — 0 to 127**

This sets the overall level for the effect sound.

* Increasing the value for Drive also causes the overall volume to rise. It may be helpful to use Output Level to adjust for the difference in volume between when Distortion is applied and when it is not applied.

## Seite 85 — DISTORTION (Fortsetzung) · PHASER · SPECTRUM · ENHANCER

**`<LowGain>` Low Gain — -15 dB to +15 dB**

This sets the bass sound quality. A larger positive value results in greater emphasis of the lower band.

**`<Hi Gain>` High Gain — -15 dB to +15 dB**

This sets the treble sound quality. A larger positive value results in greater emphasis of the higher band.

**`<Amp Type>` Amp Type — SMALL/BUILT-IN/2-STACK/3-STACK**

This simulates the characteristics of a guitar amp.

- SMALL: This simulates a compact amp.
- BUILT-IN: This simulates a built-in amp.
- 2-STACK: This simulates a large two-stack amp.
- 3-STACK: This simulates a large three-stack amp.

**`*<Pan>` Output Pan — L64 to 0 to 63R**

This sets the stereo position where the effect sound is output. L64 is leftmost, 0 is centered, and 63R is rightmost.

### ■ 4: PHASER

This takes the original sound and adds a phase-shifted sound to it to make the tone change over time, producing undulations in the sound.

*(Abbildung: Signalfluss Original → Phaser (LFO) → Mix → Pan → Ausgang.)*

**`*<Manual>` Manual — 100 Hz to 8 kHz**

This selects the frequency band to which undulations are added.

- 100 to 290 Hz: In 10 Hz steps
- 300 to 980 Hz: In 20 Hz steps
- 1 k to 8 kHz: In 100 Hz steps

**`*<Rate>` Phaser Rate — 0.05 Hz to 10.0 Hz**

This selects the cycle for the phaser sound undulations.

- 0.05 to 4.95 Hz: In 0.05 Hz steps
- 5.0 to 6.9 Hz: In 0.1 Hz steps
- 7.0 to 10.0 Hz: In 0.5 Hz steps

**`<Depth>` Phaser Depth — 0 to 127**

This sets the depth of the undulations.

**`<Res>` Resonance — 0 to 127**

This sets the amount of Phaser feedback. Larger values produce a more distinctive sound.

**`<Mix>` Mix Level — 0 to 127**

This sets the level of the phase-shifter effect sound with respect to the original sound.

**`<Pan>` Output Pan — L64 to 0 to 63R**

This sets the stereo position where the Phaser sound is output. L64 is leftmost, 0 is centered, and 63R is rightmost.

**`<Level>` Output Level — 0 to 127**

This sets the overall level for the effect sound.

### ■ 5: SPECTRUM

This is a type of filter that raises and lowers the level of a specific frequency to change the tone.

Spectrum works like an equalizer, but because the frequency for each of the bands is set at an optimal position for adding distinctiveness, you can create sounds with more characteristics than just simple compensation.

*(Abbildung: Acht Bandpassbänder Band 1–8 in Reihe.)*

The sounds are set with Bands 1 to 6. (2)

**`<Band 1>` Band 1 Level — -15 dB to +15 dB — This sets the frequency at 250 Hz.**

**`<Band 2>` Band 2 Level — -15 dB to +15 dB — This sets the frequency at 500 Hz.**

**`<Band 3>` Band 3 Level — -15 dB to +15 dB — This sets the frequency at 1000 Hz (1 kHz).**

**`<Band 4>` Band 4 Level — -15 dB to +15 dB — This sets the frequency at 1250 Hz.**

**`<Band 5>` Band 5 Level — -15 dB to +15 dB — This sets the frequency at 2000 Hz.**

**`<Band 6>` Band 6 Level — -15 dB to +15 dB — This sets the frequency at 3150 Hz.**

**`<Band 7>` Band 7 Level — -15 dB to +15 dB — This sets the frequency at 4000 Hz.**

**`<Band 8>` Band 8 Level — -15 dB to +15 dB — This sets the frequency at 8000 Hz.**

**`<Width>` Bandwidth — 1 to 5**

This setting, which is common for each Band, sets the width of the frequency band which is raised and lowered by the Level value.

**`*<Pan>` Output Pan — L64 to 0 to 63R**

This sets the stereo position where the effect sound is output. L64 is leftmost, 0 is centered, and 63R is rightmost.

**`*<Level>` Output Level — 0 to 127**

This sets the overall level for the effect sound.

### ■ 6: ENHANCER

This controls the treble harmonic components to add modulation to the sound, thus enhancing it.

*(Abbildung: Signalfluss Original → Harmonics-Generator → Mix → EQ → Ausgang.)*

## Seite 86 — ENHANCER (Fortsetzung) · AUTO-WAH · ROTARY

**`*<Sens>` Sensitivity — 0 to 127**

This sets the depth to which the Enhancer is applied.

**`*<Mix>` Mix Level — 0 to 127**

This sets the ratio for mixing the original sound with the generated harmonics.

**`<LowGain>` Low Gain — -15 dB to +15 dB**

This sets the bass sound quality. A larger positive value results in greater emphasis of the lower band.

**`<Hi Gain>` High Gain — -15 dB to +15 dB**

This sets the treble sound quality. A larger positive value results in greater emphasis of the higher band.

**`<Level>` Output Level — 0 to 127**

This sets the overall level for the effect sound.

### ■ 7: AUTO-WAH

This lets you obtain an Auto-Wah effect in which the sound is changed cyclically by cyclic movement of the filter.

*(Abbildung: Signalfluss Original → Filter (von LFO und Empfindlichkeit gesteuert) → Ausgang.)*

**`<Filter>` Filter Type — LPF/BPF**

This selects the type of filter to be used.

- LPF (Low-pass Filter): A wah effect is obtained for a wide frequency range.
- BPF (Bandpass Filter): A wah effect is obtained for a narrow frequency range.

**`<Sens>` Sensitivity — 0 to 127**

This sets the depth to which the effect is applied.

**`*<Manual>` Manual — 0 to 127**

This sets the reference frequency for the wah effect.

**`<Peak>` Peak — 0 to 127**

This sets the extent to which the wah effect is applied near the reference frequency.

Using a smaller value results in a wah effect in a wider range near the reference frequency, and using a larger value produces the effect for a narrower range.

**`*<Rate>` LFO Rate — 0.05 Hz to 10.0 Hz**

This sets the cycle for the undulations of the wah effect.

- 0.05 to 4.95 Hz: In 0.05 Hz steps
- 5.0 to 6.9 Hz: In 0.1 Hz steps
- 7.0 to 10.0 Hz: In 0.5 Hz steps

**`<Depth>` LFO Depth — 0 to 127**

This sets the depth of the undulations of the wah effect.

**`<Level>` Output Level — 0 to 127**

This sets the overall level for the effect sound.

### ■ 8: ROTARY

This simulates an old-fashioned rotary speaker, which adds undulations to the sound by rotating the speaker as it plays.

This has the greatest effect when used with an organ sound. The horn (the treble-range speaker) and the rotor (the bass-range speaker) can be combined to re-create these subtle effects.

*(Abbildung: Signalfluss Original → Rotor (Bass) + Horn (Höhen), jeweils mit eigener Rotationsgeschwindigkeit und Level, → Separation → Ausgang.)*

**`<LowSlow>` Low Frequency Slow Rate — 0.05 Hz to 10.0 Hz**

This sets the speed of rotation for the rotor (the bass-range speaker) when the Speed setting is at "SLOW."

- 0.05 to 4.95 Hz: In 0.05 Hz steps
- 5.0 to 6.9 Hz: In 0.1 Hz steps
- 7.0 to 10.0 Hz: In 0.5 Hz steps

**`<LowFast>` Low Frequency Fast Rate — 0.05 Hz to 10.0 Hz**

This sets the speed of rotation for the rotor (the bass-range speaker) when the Speed setting is at "FAST."

- 0.05 to 4.95 Hz: In 0.05 Hz steps
- 5.0 to 6.9 Hz: In 0.1 Hz steps
- 7.0 to 10.0 Hz: In 0.5 Hz steps

**`<LowAccl>` Low Frequency Acceleration — 0 to 15**

This sets the time until the rotation cycle of the rotor (the bass-range speaker) reaches a steady state when the Speed setting is switched (SLOW <-> FAST). Smaller values result in longer times.

**`<LowLvl>` Low Frequency Level — 0 to 127**

This sets the volume for the rotor (the bass-range speaker).

**`<HiSlow>` High Frequency Slow Rate — 0.05 Hz to 10.0 Hz**

This sets the speed of rotation for the horn (the treble-range speaker) when the Speed setting is at "SLOW."

- 0.05 to 4.95 Hz: In 0.05 Hz steps
- 5.0 to 6.9 Hz: In 0.1 Hz steps
- 7.0 to 10.0 Hz: In 0.5 Hz steps

**`<HiFast>` High Frequency Fast Rate — 0.05 Hz to 10.0 Hz**

This sets the speed of rotation for the horn (the treble-range speaker) when the Speed setting is at "FAST."

- 0.05 to 4.95 Hz: In 0.05 Hz steps
- 5.0 to 6.9 Hz: In 0.1 Hz steps
- 7.0 to 10.0 Hz: In 0.5 Hz steps

**`<HiAccl>` High Frequency Acceleration — 0 to 15**

This sets the time until the rotation cycle of the horn (the treble-range speaker) reaches a steady state when the Speed setting is switched (SLOW <-> FAST). Smaller values result in longer times.

**`<HiLvl>` High Frequency Level — 0 to 127**

This sets the volume for the horn (the treble-range speaker).

**`<Separation>` Separation — 0 to 127**

This sets how widely the sound expands.

**`*<Speed>` Speed — SLOW/FAST**

This toggles the rotation speed for the Rotary effect.

- SLOW: When switched from FAST, the speed of rotation slows down to a slow steady state (the value for LowSlow/HiSlow).
- FAST: When switched from SLOW, the speed of rotation speeds up to a fast steady state (the value for LowFast/HiFast).

## Seite 87 — ROTARY (Fortsetzung) · COMPRESSOR · LIMITER · HEXA-CHORUS

* You can toggle between SLOW and FAST with any Controller assigned by the Source setting for EFX Control Source (p. 46).

For instance, if Source is set to FOOT, you can toggle between SLOW and FAST by sending a foot message (Control Change #4) from an external Controller.

**`*<Level>` Output Level — 0 to 127**

This sets the overall level for the effect sound.

### ■ 9: COMPRESSOR

This stabilizes the overall level by suppressing the high level and boosting the low level.

*(Abbildung: Signalfluss Original → Kompressor → EQ → Pan → Ausgang.)*

**`<Attack>` Attack Rate — 0 to 127**

This sets the force of attack when sound is input.

**`<Sustain>` Sustain Rate — 0 to 127**

This sets the time for boosting a low-level signal to a uniform volume.

**`<Post Gain>` Post Gain — x1/x2/x4/x8**

This sets the input level.

**`<LowGain>` Low Gain — -15 dB to +15 dB**

This sets the bass sound quality. A larger positive value results in greater emphasis of the lower band.

**`<Hi Gain>` High Gain — -15 dB to +15 dB**

This sets the treble sound quality. A larger positive value results in greater emphasis of the higher band.

**`*<Pan>` Output Pan — L64 to 0 to 63R**

This sets the stereo position where the effect sound is output. L64 is leftmost, 0 is centered, and 63R is rightmost.

**`*<Level>` Output Level — 0 to 127**

This sets the overall level for the effect sound.

### ■ 10: LIMITER

Whereas the Compressor acts on both low-level and high-level signals, the Limiter compresses only high-level signals that exceed a set level. You can eliminate unwanted distortion by setting this to work only on peak input.

*(Abbildung: Signalfluss Original → Limiter → EQ → Pan → Ausgang.)*

**`<Thresh>` Threshold — 0 to 127**

This sets the level at which the Limiter effect appears. Input signals above the set level are compressed.

**`<Ratio>` Ratio — 1.5:1/2:1/4:1/100:1**

This sets how much the signals are compressed when the Limiter is applied.

**`<Release>` Release Time — 0 to 127**

This sets the interval from the time when the signal drops below the threshold level until the time the effect ceases.

**`<Gain>` Post Gain — x1/x2/x4/x8**

This sets the input level.

**`<LowGain>` Low Gain — -15 dB to +15 dB**

This sets the bass sound quality. A larger positive value results in greater emphasis of the lower band.

**`<Hi Gain>` High Gain — -15 dB to +15 dB**

This sets the treble sound quality. A larger positive value results in greater emphasis of the higher band.

**`*<Pan>` Output Pan — L64 to 0 to 63R**

This sets the stereo position where the effect sound is output. L64 is leftmost, 0 is centered, and 63R is rightmost.

**`*<Level>` Output Level — 0 to 127**

This sets the overall level for the effect sound.

### ■ 11: HEXA-CHORUS

Chorus is an effect that makes a sound thicker and broader. This applies a chorus to six sounds with different delay times (hexa-chorus).

*(Abbildung: Signalfluss Original + sechs Chorus-Stimmen mit versetzten Delayzeiten, Pan-Abweichung → Mix → Ausgang.)*

**`<Pre Dly>` Predelay Time — 0 ms to 100 ms**

This sets the interval from the time when the original sound is played until the time when the effect sound is played.

- 0 to 4.9 ms: In 0.1 ms steps
- 5.0 to 9.5 ms: In 0.5 ms steps
- 10 to 49 ms: In 1 ms steps
- 50 to 100 ms: In 2 ms steps

**`*<Rate>` Chorus Rate — 0.05 Hz to 10.0 Hz**

This sets the cycle for the chorus sound undulations.

- 0.05 to 4.95 Hz: In 0.05 Hz steps
- 5.0 to 6.9 Hz: In 0.1 Hz steps
- 7.0 to 10.0 Hz: In 0.5 Hz steps

**`<Depth>` Chorus Depth — 0 to 127**

This sets the depth of the undulations of the chorus sound.

**`<Dly Dev>` Predelay Deviation — 0 to 20**

Predelay is the time interval from when the direct sound is played until the chorus sound is played. This parameter staggers the predelay for each hexa-chorus sound by the value set. A larger value results in a greater shift between each hexa-chorus sound.

**`<Dpt Dev>` Depth Deviation — -20 to +20**

This sets the deviated depth for the respective hexa-chorus sounds.

Larger values produce wider deviated depth for the chorus sound.

**`<Pan Dev>` Pan Deviation — 0 to 20**

This sets the spread in stereo position for the respective hexa-chorus sounds. Larger values produce wider stereo positions for the chorus sound. When set to zero, all chorus sounds are centered. At 20, the sounds are spaced at 30-degree intervals, starting from the center.

## Seite 88 — HEXA-CHORUS (Fortsetzung) · TREMOLO-CHORUS · SPACE-D · STEREO-CHORUS

**`<Balance>` Effect Balance — D100:0E to D0:100E**

This sets the balance for the levels of the original sound and the effect sound.

**`<Level>` Output Level — 0 to 127**

This sets the overall level for the effect sound.

### ■ 12: TREMOLO-CHORUS

This is a chorus with a tremolo effect, which adds cyclic undulations in volume.

*(Abbildung: Signalfluss Original + Chorus (LFO) → Tremolo (LFO) → Mix → Ausgang.)*

**`<Pre Dly>` Predelay Time — 0 ms to 100 ms**

This sets the interval from the time when the original sound is played until the time when the chorus sound is played.

- 0 to 4.9 ms: In 0.1 ms steps
- 5.0 to 9.5 ms: In 0.5 ms steps
- 10 to 49 ms: In 1 ms steps
- 50 to 100 ms: In 2 ms steps

**`<ChoRate>` Chorus Rate — 0.05 Hz to 10.0 Hz**

This sets the cycle for the chorus sound undulations.

- 0.05 to 4.95 Hz: In 0.05 Hz steps
- 5.0 to 6.9 Hz: In 0.1 Hz steps
- 7.0 to 10.0 Hz: In 0.5 Hz steps

**`<Cho Dpt>` Chorus Depth — 0 to 127**

This sets the depth of the undulations of the chorus sound.

**`<Phase>` Chorus Phase — 0 to 180 (5)**

This sets how the chorus sound is spread.

**`*<TrmRate>` Tremolo Rate — 0.05 Hz to 10.0 Hz**

This sets the cycle for the undulations of the Tremolo effect. Larger values make for a faster cycle.

- 0.05 to 4.95 Hz: In 0.05 Hz steps
- 5.0 to 6.9 Hz: In 0.1 Hz steps
- 7.0 to 10.0 Hz: In 0.5 Hz steps

**`<Trm Sep>` Tremolo Separation — 0 to 127**

This sets how the Tremolo effect expands.

**`*<Balance>` Effect Balance — D100:0E to D0:100E**

This sets the balance for the levels of the original sound and the effect sound (chorus sound).

**`<Level>` Output Level — 0 to 127**

This sets the overall level for the effect sound.

### ■ 13: SPACE-D

This is a multiple chorus which applies two-phase modulation in stereo. One feature of this effect is that it produces a clear chorus effect with no feeling of discordance.

*(Abbildung: Signalfluss L/R durch zwei gegenphasige Modulationsstufen → Mix → EQ → Ausgang.)*

**`<Pre Dly>` Predelay Time — 0 ms to 100 ms**

This sets the interval from the time when the original sound is played until the time when the chorus sound is played.

- 0 to 4.9 ms: In 0.1 ms steps
- 5.0 to 9.5 ms: In 0.5 ms steps
- 10 to 49 ms: In 1 ms steps
- 50 to 100 ms: In 2 ms steps

**`*<Rate>` Chorus Rate — 0.05 Hz to 10.0 Hz**

- 0.05 to 4.95 Hz: In 0.05 Hz steps
- 5.0 to 6.9 Hz: In 0.1 Hz steps
- 7.0 to 10.0 Hz: In 0.5 Hz steps

**`<Depth>` Chorus Depth — 0 to 127**

This sets the depth of the undulations of the chorus sound.

**`<Phase>` Phase — 0 to 180**

This sets how the chorus sound is spread.

**`<LowGain>` Low Gain — -15 dB to +15 dB**

This sets the bass sound quality for the chorus sound. A larger positive value results in greater emphasis of the lower band.

**`<Hi Gain>` High Gain — -15 dB to +15 dB**

This sets the treble sound quality for the chorus sound. A larger positive value results in greater emphasis of the higher band.

**`*<Balance>` Effect Balance — D100:0E to D0:100E**

This sets the balance for the levels of the original sound and the effect sound (chorus sound).

**`<Level>` Output Level — 0 to 127**

This sets the overall level for the effect sound.

### ■ 14: STEREO-CHORUS

This is a chorus with full stereo output. It makes the sound thicker and broader.

*(Abbildung: Signalfluss L/R durch je einen Chorus (Filter, Predelay, LFO) → Mix → EQ → Ausgang.)*

**`<Pre Dly>` Predelay Time — 0 ms to 100 ms**

This sets the interval from the time when the original sound is played until the time when the chorus sound is played.

- 0 to 4.9 ms: In 0.1 ms steps
- 5.0 to 9.5 ms: In 0.5 ms steps
- 10 to 49 ms: In 1 ms steps
- 50 to 100 ms: In 2 ms steps

**`*<Rate>` Chorus Rate — 0.05 Hz to 10.0 Hz**

This sets the cycle for the chorus sound undulations.

## Seite 89 — STEREO-CHORUS (Fortsetzung) · STEREO-FLANGER · STEP-FLANGER

- 0.05 to 4.95 Hz: In 0.05 Hz steps
- 5.0 to 6.9 Hz: In 0.1 Hz steps
- 7.0 to 10.0 Hz: In 0.5 Hz steps

**`<Depth>` Chorus Depth — 0 to 127**

This sets the depth of the undulations of the chorus sound.

**`<Phase>` Phase — 0 to 180**

This sets how the chorus sound is spread.

**`<Filter Type>` Filter Type — OFF/LPF/HPF**

This selects the type of filter applied to the chorus sound.

- LPF (Low-pass Filter): The band higher than the value set for the cutoff frequency is eliminated.
- HPF (High-pass Filter): The band lower than the value set for the cutoff frequency is eliminated.

**`<Cutoff>` Cutoff Frequency — 200/250/315/400/500/630/800/1000/1250/1600/2000/2500/3150/4000/5000/6300/8000 (200 Hz to 8 kHz)**

This sets the frequency that serves as the reference when a specific frequency band is cut off by a filter.

**`<LowGain>` Low Gain — -15 dB to +15 dB**

This sets the bass sound quality for the chorus sound. A larger positive value results in greater emphasis of the lower band.

**`<Hi Gain>` High Gain — -15 dB to +15 dB**

This sets the treble sound quality for the chorus sound. A larger positive value results in greater emphasis of the higher band.

**`*<Balance>` Effect Balance — D100:0E to D0:100E**

This sets the balance for the levels of the original sound and the effect sound (chorus sound).

**`<Level>` Output Level — 0 to 127**

This sets the overall level for the effect sound.

### ■ 15: STEREO-FLANGER

This is a Flanger with full stereo output (the left and right LFOs are in phase). The depth of the effect can be increased to obtain a sound that moves up and down, like a jet taking off or landing.

*(Abbildung: Signalfluss L/R durch je einen Flanger (Filter, Predelay, LFO, Feedback) → Mix → EQ → Ausgang.)*

**`<Pre Dly>` Predelay Time — 0 ms to 100 ms**

This sets the interval from the time when the original sound is played until the time when the flanger sound is played.

- 0 to 4.9 ms: In 0.1 ms steps
- 5.0 to 9.5 ms: In 0.5 ms steps
- 10 to 49 ms: In 1 ms steps
- 50 to 100 ms: In 2 ms steps

**`*<Rate>` LFO Rate — 0.05 Hz to 10.0 Hz**

This sets the cycle for the flanger undulations.

- 0.05 to 4.95 Hz: In 0.05 Hz steps
- 5.0 to 6.9 Hz: In 0.1 Hz steps
- 7.0 to 10.0 Hz: In 0.5 Hz steps

**`<Depth>` LFO Depth — 0 to 127**

This sets the depth of the flanger undulations.

**`*<Fbk>` Feedback — -98% to +98%**

This sets the percentage of the flanger sound output signal that is returned to the input signal.

When the value is positive, an output that is in phase is returned to the input signal. Entering a negative value causes a signal of inverted phase to be returned to the input signal. There is no feedback when the value is zero.

You can set a value from -98% to +98%, in steps of 2%.

**`<Phase>` Phase — 0 to 180**

This sets how the flanger sound is spread.

**`<Filter>` Filter Type — OFF/LPF/HPF**

This selects the type of filter applied to the flanger sound.

- LPF (Low-pass Filter): The band higher than the value set for the cutoff frequency is eliminated.
- HPF (High-pass Filter): The band lower than the value set for the cutoff frequency is eliminated.

**`<Cutoff>` Cutoff Frequency — 200/250/315/400/500/630/800/1000/1250/1600/2000/2500/3150/4000/5000/6300/8000 (200 Hz to 8 kHz)**

This sets the frequency that serves as the reference when a specific frequency band is cut off by a filter.

**`<LowGain>` Low Gain — -15 dB to +15 dB**

This sets the bass sound quality. A larger positive value results in greater emphasis of the lower band.

**`<Hi Gain>` High Gain — -15 dB to +15 dB**

This sets the treble sound quality. A larger positive value results in greater emphasis of the higher band.

**`<Balance>` Effect Balance — D100:0E to D0:100E**

This sets the balance for the levels of the original sound and the effect sound (flanger sound).

**`<Level>` Output Level — 0 to 127**

This sets the overall level for the effect sound.

### ■ 16: STEP-FLANGER

This is a flanger that makes step-wise changes in the pitch of the flanging. By setting the step rate to the length of a note, you can synchronize the changes in pitch to the MIDI clock of the JV-1080 or an external device.

**`<Pre Dly>` Predelay Time — 0 ms to 100 ms**

This sets the interval from the time when the original sound is played until the time when the flanger sound is played.

- 0 to 4.9 ms: In 0.1 ms steps
- 5.0 to 9.5 ms: In 0.5 ms steps
- 10 to 49 ms: In 1 ms steps
- 50 to 100 ms: In 2 ms steps

**`<Rate>` LFO Rate — 0.05 Hz to 10.0 Hz**

This sets the cycle for the flanger undulations.

## Seite 90 — STEP-FLANGER (Fortsetzung) (6) · STEREO-DELAY (6)

- 0.05 to 4.95 Hz: In 0.05 Hz steps
- 5.0 to 6.9 Hz: In 0.1 Hz steps
- 7.0 to 10.0 Hz: In 0.5 Hz steps

**`<Depth>` LFO Depth — 0 to 127**

This sets the depth of the flanger undulations.

**`*<Fbk>` Feedback — -98% to +98%**

This sets the percentage of the flanger sound output signal that is returned to the input signal.

When the value is positive, an output that is in phase is returned to the input signal. Entering a negative value causes a signal of inverted phase to be returned to the input signal. There is no feedback when the value is zero.

You can set a value from -98% to +98%, in steps of 2%.

**`*<Step Rate>` Step Rate — 0.05 Hz to 10.0 Hz (6)**

This sets the cycle of the step-wise pitch changes. When set to the length of a note, the changes in pitch can be synchronized to the MIDI clock of the JV-1080 or an external device.

*(Im Scan unleserlich; Parameterliste gemäß Gegenquellen rekonstruiert. Im Original ist hier vermutlich zusätzlich die Einstellung als Notenlänge (MIDI-Clock-Synchronisation) möglich.)*

**`<Phase>` Phase — 0 to 180**

This sets how the flanger sound is spread.

**`<LowGain>` Low Gain — -15 dB to +15 dB (6)**

This sets the bass sound quality. A larger positive value results in greater emphasis of the lower band.

**`<Hi Gain>` High Gain — -15 dB to +15 dB (6)**

This sets the treble sound quality. A larger positive value results in greater emphasis of the higher band.

**`*<Balance>` Effect Balance — D100:0E to D0:100E (6)**

This sets the balance for the levels of the original sound and the effect sound (flanger sound).

**`<Level>` Output Level — 0 to 127 (6)**

This sets the overall level for the effect sound.

### ■ 17: STEREO-DELAY (6)

This delay lets you set independent delay times for left and right.

```text
L -->-- Delay -->-- EQ --<
                          \                      NORMAL: Feedback je Kanal
                           v                     CROSS:  Feedback jeweils zum
                          Feedback                anderen Kanal
                           ^
                          /
R -->-- Delay -->-- EQ --<
```

**`<Mode>` Feedback Mode — NORMAL/CROSS (6)**

This sets the feedback mode.

When set to "CROSS," the delayed sound of each channel is fed back to the other channel, making the delayed sound jump back and forth from left to right.

**`<Delay L>` Delay Time Left — 0 ms to 500 ms (6)**

This sets the time until the left (L) delayed sound is played.

- 0 to 4.9 ms: In 0.1 ms steps
- 5.0 to 9.5 ms: In 0.5 ms steps
- 10 to 39 ms: In 1 ms steps
- 40 to 290 ms: In 10 ms steps
- 300 to 500 ms: In 20 ms steps

* When set as a note value, the Delay Time can be synchronized with the module's internal clock or the MIDI clock arriving from an external device. You can use the Clock Source system parameter (p. 66, p. 67) to select which source you want to use. (6)

**`<Delay R>` Delay Time Right — 0 ms to 500 ms (6)**

This sets the time until the right (R) delayed sound is played.

* The setting values are the same as for Delay Time Left.

**`<Fbk Phase L>` Feedback Phase Left — NORMAL/INVERSE (6)**

This sets the phase of the feedback signal for the left channel.

**`<Fbk Phase R>` Feedback Phase Right — NORMAL/INVERSE (6)**

This sets the phase of the feedback signal for the right channel.

**`*<Fbk>` Feedback — -98% to +98% (6)**

This sets the percentage of the delayed sound output signal that is returned to the input signal.

Larger values result in more repetitions of the delayed sound. When the value is positive, an output that is in phase is returned to the input signal. Entering a negative value causes a signal of inverted phase to be returned to the input signal. There is no feedback when the value is zero.

You can set a value from -98% to +98%, in steps of 2%.

**`<HF Damp>` High-Frequency Damp — 200/250/315/400/500/630/800/1000/1250/1600/2000/2500/3150/4000/5000/6300/8000 (200 Hz to 8 kHz), BYPASS (6)**

This sets the frequency at which the high-frequency components of the reverb sound are cut off.

The degree to which the high-frequency components of a reverb sound are attenuated depends on the composition of surrounding walls. HF Damp (high-frequency damp) is a parameter which simulates this by attenuating the high-frequency components.

A lower cutoff frequency results in a sedate sound, while a higher frequency produces a brighter sound. When set to "BYPASS," no high-frequency components are cut off.

## Seite 91 — STEREO-DELAY (Fortsetzung) · MODULATION-DELAY · TRIPLE-TAP-DELAY

**`<LowGain>` Low Gain — -15 dB to +15 dB**

This sets the bass sound quality for the reverb sound. A larger positive value results in greater emphasis of the lower band.

**`<Hi Gain>` High Gain — -15 dB to +15 dB**

This sets the treble sound quality for the reverb sound. A larger positive value results in greater emphasis of the higher band.

**`*<Balance>` Effect Balance — D100:0E to D0:100E**

This sets the balance for the levels of the original sound and the effect sound (reverb sound).

**`<Level>` Output Level — 0 to 127**

This sets the overall level for the effect sound.

### ■ 18: MODULATION-DELAY

This lets you add modulation to a delayed sound to create an effect that resembles a flanger.

*(Abbildung: Feedback-Modus NORMAL — jedes Kanal-EQ-Ausgangssignal wird in den eigenen Delay-Eingang zurückgeführt.)*

*(Abbildung: Feedback-Modus CROSS — das Ausgangssignal jedes Kanals wird in den Delay-Eingang des jeweils anderen Kanals zurückgeführt; das Delay-Signal springt dadurch zwischen links und rechts hin und her.)*

**`<Delay L>` Delay Time Left — 0 ms to 500 ms**

This sets the time until the left (L) delayed sound is played.

- 0 to 4.9 ms: In 0.1 ms steps
- 5.0 to 9.5 ms: In 0.5 ms steps
- 10 to 39 ms: In 1 ms steps
- 40 to 290 ms: In 10 ms steps
- 300 to 500 ms: In 20 ms steps

**`<Delay R>` Delay Time Right — 0 ms to 500 ms**

This sets the time until the right (R) delayed sound is played.

* The setting values are the same as for Delay Time Left.

**`<Fbk>` Feedback — -98% to +98%**

This sets the percentage of the delayed sound output signal that is returned to the input signal.

Larger values result in more repetitions of the delayed sound. When the value is positive, an output that is in phase is returned to the input signal. Entering a negative value causes a signal of inverted phase to be returned to the input signal. There is no feedback when the value is zero.

You can set a value from -98% to +98%, in steps of 2%.

**`<Mode>` Feedback Mode — NORMAL/CROSS**

This sets the feedback mode.

When set to "CROSS," the delayed sound of each channel is fed back to the other channel, making the delayed sound jump back and forth from left to right.

**`*<Rate>` Modulation Rate — 0.05 Hz to 10.0 Hz**

This sets the speed with which the modulation effect is applied.

- 0.05 to 4.95 Hz: In 0.05 Hz steps
- 5.0 to 6.9 Hz: In 0.1 Hz steps
- 7.0 to 10.0 Hz: In 0.5 Hz steps

**`<Depth>` Modulation Depth — 0 to 127**

This sets the depth of the modulation effect.

**`<Phase>` Phase — 0 to 180**

This sets how the modulation sound expands.

**`<HF Damp>` High-Frequency Damp — 200/250/315/400/500/630/800/1000/1250/1600/2000/2500/3150/4000/5000/6300/8000 (200 Hz to 8 kHz), BYPASS**

This sets the frequency at which the high-frequency components of the reverb sound are cut off.

The degree to which the high-frequency components of a reverb sound are attenuated depends on the composition of surrounding walls. HF Damp (high-frequency damp) is a parameter which simulates this by attenuating the high-frequency components.

A lower cutoff frequency results in a sedate sound, while a higher frequency produces a brighter sound. When set to "BYPASS," no high-frequency components are cut off.

**`<LowGain>` Low Gain — -15 dB to +15 dB**

This sets the bass sound quality. A larger positive value results in greater emphasis of the lower band.

**`<Hi Gain>` High Gain — -15 dB to +15 dB**

This sets the treble sound quality. A larger positive value results in greater emphasis of the higher band.

**`*<Balance>` Effect Balance — D100:0E to D0:100E**

This sets the balance for the levels of the original sound and the effect sound.

**`<Level>` Output Level — 0 to 127**

This sets the overall level for the effect sound.

### ■ 19: TRIPLE-TAP-DELAY

This delay lets you set different delay times for three directions — center (C), left (L), and right (R).

By setting the delay time to the length of a note, you can synchronize the delayed sound to the MIDI clock signal from an internal or external device.

This effect is used when you want to apply a delay that is synchronized to the performance tempo of a sequencer or some other instrument.

*(Abbildung: Signalfluss Original → drei Delay-Zweige C/L/R mit eigenen Delayzeiten und Levels → Mix → EQ → Ausgang.)*

**`<Delay C>` Delay Time Center — 200 ms to 1000 ms / Notenwerte (7)**

This sets the delay time for the delayed sound that is output from the center (C).

- 200 to 545 ms: In 5 ms steps
- 550 to 1000 ms: In 10 ms steps

* When set as a note value, the Delay Time can be synchronized with the module's internal clock or the MIDI clock arriving from an external device. You can use the Clock Source system parameter (p. 66, p. 67) to select which source you want to use, either the internal clock or the MIDI clock.

## Seite 92 — TRIPLE-TAP-DELAY (Fortsetzung) · QUADRUPLE-TAP-DELAY

* When set as a numeric value, the MIDI clock will be ignored. Note also that even if a note value has been set, the module's default tempo (see p. 42, p. 57) will be used for synchronization whenever the MIDI clock has not arrived from an external device.

**`<Delay L>` Delay Time Left**

This sets the delay time for the delayed sound that is output from the left (L).

* The setting values are the same as for Delay Time Center.

**`<Delay R>` Delay Time Right**

This sets the delay time for the delayed sound that is output from the right (R).

* The setting values are the same as for Delay Time Center.

**`<Fbk>` Feedback — -98% to +98%**

This sets the amount of feedback for the delayed sound. "Feedback" refers to returning a portion of the output signal to the input signal.

This sets the percentage of the in-phase or inverted-phase output signal (positive or negative value) that is returned to the input.

You can set a value from -98% to +98%, in steps of 2%. No feedback is applied when this is set to zero.

**`<Level C>` Center Level — 0 to 127**

This sets the volume for the center delayed sound.

**`<Level L>` Left Level — 0 to 127**

This sets the volume for the left delayed sound.

**`<Level R>` Right Level — 0 to 127**

This sets the volume for the right delayed sound.

**`<HF Damp>` High-Frequency Damp — 200/250/315/400/500/630/800/1000/1250/1600/2000/2500/3150/4000/5000/6300/8000 (200 Hz to 8 kHz), BYPASS**

This sets the frequency at which the high-frequency components of the reverb sound are cut off.

The degree to which the high-frequency components of a reverb sound are attenuated depends on the composition of surrounding walls. HF Damp (high-frequency damp) is a parameter which simulates this by attenuating the high-frequency components.

A lower cutoff frequency results in a sedate sound, while a higher frequency produces a brighter sound. When set to "BYPASS," no high-frequency components are cut off.

**`<LowGain>` Low Gain — -15 dB to +15 dB**

This sets the bass sound quality. A larger positive value results in greater emphasis of the lower band.

**`<Hi Gain>` High Gain — -15 dB to +15 dB**

This sets the treble sound quality. A larger positive value results in greater emphasis of the higher band.

**`*<Balance>` Effect Balance — D100:0E to D0:100E**

This sets the balance for the levels of the original sound and the effect sound.

**`<Level>` Output Level — 0 to 127**

This sets the overall level for the effect sound.

### ■ 20: QUADRUPLE-TAP-DELAY

This delay lets you set four independent delay times.

By setting the delay time to the length of a note, you can synchronize the delayed sound to the MIDI clock signal from an internal or external device.

This effect is used when you want to apply delays that are synchronized to the performance tempo of a sequencer or some other instrument.

* The stereo positions of the delayed sounds 1 to 4 are as follows (8):

```text
links                                          rechts
  4        3        |        2        1
```

**`<Delay1>` Delay Time 1 — 200 ms to 1000 ms / Notenwerte (7)**

This sets the interval from the time when the original sound is played until the delayed sound (1) is played.

- 200 to 545 ms: In 5 ms steps
- 550 to 1000 ms: In 10 ms steps

* When set as a note value, the Delay Time can be synchronized with the module's internal clock or the MIDI clock arriving from an external device. For details, refer to "Triple Tap Delay."
* The setting values for Delay Time 2 to Delay Time 4 are the same.

**`<Delay2>` Delay Time 2 — 200 ms to 1000 ms / Notenwerte (7)**

This sets the interval from the time when the original sound is played until the delayed sound (2) is played.

**`<Delay3>` Delay Time 3 — 200 ms to 1000 ms / Notenwerte (7)**

This sets the interval from the time when the original sound is played until the delayed sound (3) is played.

**`<Delay4>` Delay Time 4 — 200 ms to 1000 ms / Notenwerte (7)**

This sets the interval from the time when the original sound is played until the delayed sound (4) is played.

**`<Level 1>` Level 1 — 0 to 127**

This sets the volume for the delayed sound (1).

**`<Level 2>` Level 2 — 0 to 127**

This sets the volume for the delayed sound (2).

**`<Level 3>` Level 3 — 0 to 127**

This sets the volume for the delayed sound (3).

**`<Level 4>` Level 4 — 0 to 127**

This sets the volume for the delayed sound (4).

**`*<Fbk>` Feedback — -98% to +98%**

This sets the amount of feedback for the delayed sound. "Feedback" refers to returning a portion of the output signal to the input signal.

This sets the percentage of the in-phase or inverted-phase output signal (positive or negative value) that is returned to the input.

You can set a value from -98% to +98%, in steps of 2%. No feedback is applied when this is set to zero.

**`<HF Damp>` High-Frequency Damp — 200/250/315/400/500/630/800/1000/1250/1600/2000/2500/3150/4000/5000/6300/8000 (200 Hz to 8 kHz), BYPASS**

## Seite 93 — QUADRUPLE-TAP-DELAY (Fortsetzung) · TIME-CONTROL-DELAY · 2VOICE-PITCH-SHIFTER

This sets the frequency at which the high-frequency components of the reverb sound are cut off.

The degree to which the high-frequency components of a reverb sound are attenuated depends on the composition of surrounding walls. HF Damp (high-frequency damp) is a parameter which simulates this by attenuating the high-frequency components.

A lower cutoff frequency results in a sedate sound, while a higher frequency produces a brighter sound. When set to "BYPASS," no high-frequency components are cut off.

**`*<Balance>` Effect Balance — D100:0E to D0:100E**

This sets the balance for the levels of the original sound and the effect sound (delayed sound).

**`<Level>` Output Level — 0 to 127**

This sets the overall level for the effect sound.

### ■ 21: TIME-CONTROL-DELAY

This lets you control a delay time in real time.

When the delay time has been made to change, the delay time and pitch of the delayed sound change at the speed set for Acceleration. Depending on the settings you use, you can achieve some really tricky effects with this.

*(Abbildungen: Verlauf der Delayzeit bei Steuerung von außen; die Tonhöhe des verzögerten Signals steigt bzw. fällt entsprechend der Änderungsgeschwindigkeit.)*

You can use a Controller assigned with EFX Control Source (p. 46) to control the delay time. For example, if you set Source to "Expression," you can control the delay time with the expression pedal as an external controller.

**`*<Delay>` Delay Time — 200 ms to 1000 ms**

This sets the interval from the time when the original sound is played until the delayed sound is played.

- 200 to 595 ms: In 5 ms steps
- 600 to 1000 ms: In 10 ms steps

**`<Accel>` Acceleration — 0 to 15**

This makes the delay interval for the delayed sound approach the setting value from zero.

**`*<Fbk>` Feedback — -98% to +98%**

This sets the amount of feedback for the delayed sound. "Feedback" refers to returning a portion of the output signal to the input signal.

This sets the percentage of the in-phase or inverted-phase output signal (positive or negative value) that is returned to the input.

You can set a value from -98% to +98%, in steps of 2%. No feedback is applied when this is set to zero.

**`<Pan>` Output Pan — L64 to 0 to 63R (9)**

This sets the stereo position where the effect sound is output. L64 is leftmost, 0 is centered, and 63R is rightmost.

**`<HF Damp>` High-Frequency Damp — 200/250/315/400/500/630/800/1000/1250/1600/2000/2500/3150/4000/5000/6300/8000 (200 Hz to 8 kHz), BYPASS**

This sets the frequency at which the high-frequency components of the reverb sound are cut off.

The degree to which the high-frequency components of a reverb sound are attenuated depends on the composition of surrounding walls. HF Damp (high-frequency damp) is a parameter which simulates this by attenuating the high-frequency components.

A lower cutoff frequency results in a sedate sound, while a higher frequency produces a brighter sound. When set to "BYPASS," no high-frequency components are cut off.

**`<LowGain>` Low Gain — -15 dB to +15 dB**

This sets the bass sound quality. A larger positive value results in greater emphasis of the lower band.

**`<Hi Gain>` High Gain — -15 dB to +15 dB**

This sets the treble sound quality. A larger positive value results in greater emphasis of the higher band.

**`<Balance>` Effect Balance — D100:0E to D0:100E**

This sets the balance for the levels of the original sound and the effect sound.

**`<Level>` Output Level — 0 to 127**

This sets the overall level for the effect sound.

### ■ 22: 2VOICE-PITCH-SHIFTER

This changes the pitch of the original sound. You can make subtle changes in two different pitches.

**`*<CoarseA>` Coarse Pitch A — -24 to +12**

This sets the amount of change in pitch for pitch-shifted sound A, in half-tone increments.

You can make a setting up to one octave higher or two octaves lower.

**`<FineA>` Fine Pitch A — -100 to +100**

This sets the amount of change in pitch for pitch-shifted sound A, in increments of 2 cents (a cent is 1/100th of a half-tone).

**`<Pan A>` Output Pan A — L64 to 0 to 63R**

This sets the stereo position at which pitch-shifted sound A is output. L64 is leftmost, 0 is centered, and 63R is rightmost.

**`<PreDlyA>` Predelay Time A — 0 ms to 500 ms**

This sets the delay time for pitch-shifted sound A.

- 0 to 4.9 ms: In 0.1 ms steps
- 5.0 to 9.5 ms: In 0.5 ms steps
- 10 to 39 ms: In 1 ms steps
- 40 to 290 ms: In 10 ms steps
- 300 to 500 ms: In 20 ms steps

**`*<CoarseB>` Coarse Pitch B — -24 to +12**

This sets the amount of change in pitch for pitch-shifted sound B, in half-tone increments.

You can make a setting up to one octave higher or two octaves lower.

**`<FineB>` Fine Pitch B — -100 to +100**

This sets the amount of change in pitch for pitch-shifted sound B, in increments of 2 cents (a cent is 1/100th of a half-tone).

**`<Pan B>` Output Pan B — L64 to 0 to 63R**

This sets the stereo position at which pitch-shifted sound B is output. L64 is leftmost, 0 is centered, and 63R is rightmost.

## Seite 94 — 2VOICE-PITCH-SHIFTER (Fortsetzung) · FBK-PITCH-SHIFTER · REVERB

**`<PreDlyB>` Predelay Time B — 0 ms to 500 ms**

This sets the delay time for pitch-shifted sound B.

- 0 to 4.9 ms: In 0.1 ms steps
- 5.0 to 9.5 ms: In 0.5 ms steps
- 10 to 39 ms: In 1 ms steps
- 40 to 290 ms: In 10 ms steps
- 300 to 500 ms: In 20 ms steps

**`<Mode>` Pitch Shift Mode — 1 to 5**

This selects the pitch shift mode. Larger mode numbers result in longer response times but less undulations in the sound.

**`<Lvl Bal>` Level Balance — A100:0B to A0:100B**

This sets the volume balance for pitch-shifted sounds A and B.

**`<Balance>` Effect Balance — D100:0E to D0:100E**

This sets the balance for the levels of the original sound and the effect sound.

*(Abbildung: Signalfluss Original → Pitch Shifter A + Pitch Shifter B (panoriert) → Mix → Ausgang.)*

**`<Level>` Output Level — 0 to 127**

This sets the overall level for the effect sound.

### ■ 23: FBK-PITCH-SHIFTER (Feedback Pitch Shifter)

This is a pitch shifter with a feedback loop.

*(Abbildung: Signalfluss Original → Pitch Shifter → Feedback-Schleife zurück zum Eingang → Pan → EQ → Ausgang.)*

**`*<Coarse>` Coarse Pitch — -24 to +12**

This sets the amount of change in pitch for the pitch-shifted sound, in half-tone increments. You can make a setting up to one octave higher or two octaves lower.

**`<Fine>` Fine Pitch — -100 to +100**

This sets the amount of change in pitch for the pitch-shifted sound, in increments of 2 cents (a cent is 1/100th of a half-tone).

**`<Pan>` Output Pan — L64 to 0 to 63R**

This sets the stereo position where the pitch-shifted sound is output. L64 is leftmost, 0 is centered, and 63R is rightmost.

**`<PreDly>` Predelay Time — 0 ms to 500 ms**

This sets the delay time for the pitch-shifted sound.

- 0 to 4.9 ms: In 0.1 ms steps
- 5.0 to 9.5 ms: In 0.5 ms steps
- 10 to 39 ms: In 1 ms steps
- 40 to 290 ms: In 10 ms steps
- 300 to 500 ms: In 20 ms steps

**`<Mode>` Pitch Shift Mode — 1 to 5**

This selects the pitch shift mode. Larger mode numbers result in longer response times but less undulations in the sound.

**`*<Feedback>` Feedback — -98% to +98%**

This sets the amount of feedback for the pitch-shifted sound. "Feedback" refers to returning a portion of the output signal to the input signal.

This sets the percentage of the in-phase or inverted-phase output signal (positive or negative value) that is returned to the input.

You can set a value from -98% to +98%, in steps of 2%. No feedback is applied when this is set to zero.

**`<Low Gain>` Low Gain — -15 dB to +15 dB**

This sets the bass sound quality. A larger positive value results in greater emphasis of the lower band.

**`<Hi Gain>` High Gain — -15 dB to +15 dB**

This sets the treble sound quality. A larger positive value results in greater emphasis of the higher band.

**`<Balance>` Effect Balance — D100:0E to D0:100E**

This sets the balance for the levels of the original sound and the effect sound.

**`<Level>` Output Level — 0 to 127**

This sets the overall level for the effect sound.

### ■ 24: REVERB

This adds lingering reverberations to the original sound to simulate sounds played in a spacious setting.

**`<Type>` Reverb Type — ROOM1/ROOM2/STAGE1/STAGE2/HALL1/HALL2**

This selects the type of reverb.

- ROOM1: Short, high-density reverb
- ROOM2: Short, low-density reverb
- STAGE1: Reverb with many later reverberations
- STAGE2: Reverb with strong initial reflection
- HALL1: Clear reverb
- HALL2: Rich reverb

**`<Pre Dly>` Predelay Time — 0 ms to 100 ms**

This sets the interval from the time when the original sound is played until the time when the REVERB sound is played.

- 0 to 4.9 ms: In 0.1 ms steps
- 5.0 to 9.5 ms: In 0.5 ms steps
- 10 to 49 ms: In 1 ms steps
- 50 to 100 ms: In 2 ms steps

**`*<Time>` Reverb Time — 0 to 127**

This sets the time from when the reverb sound starts until it fades away.

**`<HF Damp>` High-Frequency Damp — 200/250/315/400/500/630/800/1000/1250/1600/2000/2500/3150/4000/5000/6300/8000 (200 Hz to 8 kHz), BYPASS**

This sets the frequency at which the high-frequency components of the reverb sound are cut off.

The degree to which the high-frequency components of a reverb sound are attenuated depends on the composition of surrounding walls. HF Damp (high-frequency damp) is a parameter which simulates this by attenuating the high-frequency components.

A lower cutoff frequency results in a sedate sound, while a higher frequency produces a brighter sound. When set to "BYPASS," no high-frequency components are cut off.

**`<LowGain>` Low Gain — -15 dB to +15 dB**

This sets the bass sound quality. A larger positive value results in greater emphasis of the lower band.

## Seite 95 — REVERB (Fortsetzung) · GATE-REVERB · OVERDRIVE -> CHORUS · OVERDRIVE -> FLANGER

**`<Hi Gain>` High Gain — -15 dB to +15 dB**

This sets the treble sound quality. A larger positive value results in greater emphasis of the higher band.

**`*<Balance>` Effect Balance — D100:0E to D0:100E**

This sets the balance for the levels of the original sound and the effect (reverb) sound.

**`<Level>` Output Level — 0 to 127**

This sets the overall level for the effect sound.

### ■ 25: GATE-REVERB

This reverb mutes out the lingering reverberations while they are in progress.

*(Abbildung: Hüllkurve des Gate-Reverbs mit Gate Time.)*

**`<Type>` Reverb Type — NORMAL/REVERSE/SWEEP1/SWEEP2**

This selects the type of reverb.

- NORMAL: This is a normal gate reverb.
- REVERSE: With this type, the reverb is rotated in reverse.
- SWEEP1: The reverb sound moves from right to left.
- SWEEP2: The reverb sound moves from left to right.

**`<Pre Dly>` Predelay Time — 0 ms to 100 ms**

This sets the interval from the time when the original sound is played until the time when the REVERB sound is played.

- 0 to 4.9 ms: In 0.1 ms steps
- 5.0 to 9.5 ms: In 0.5 ms steps
- 10 to 49 ms: In 1 ms steps
- 50 to 100 ms: In 2 ms steps

**`<GateTime>` Gate Time — 5 to 500**

This sets the interval from the time the reverb sound starts until the time when it is muted.

**`<LowGain>` Low Gain — -15 dB to +15 dB**

This sets the bass sound quality. A larger positive value results in greater emphasis of the lower band.

**`<Hi Gain>` High Gain — -15 dB to +15 dB**

This sets the treble sound quality. A larger positive value results in greater emphasis of the higher band.

**`*<Balance>` Effect Balance — D100:0E to D0:100E**

This sets the balance for the levels of the original sound and the effect (reverb) sound.

**`*<Level>` Output Level — 0 to 127**

This sets the overall level for the effect sound.

### ■ 26: OVERDRIVE -> CHORUS

With this type, the Overdrive is connected in series with the Chorus.

```text
Original --> Overdrive --> Chorus --> Ausgang
```

**`<Drive>` Drive — 0 to 127**

This sets the strength of the overdrive sound distortion.

**`*<Pan>` Overdrive Pan — L64 to 0 to 63R**

This sets the stereo position where the overdrive sound is output. L64 is leftmost, 0 is centered, and 63R is rightmost.

**`<Pre Dly>` Chorus Predelay — 0 ms to 100 ms**

This sets the interval from the time when the original sound is played until the time when the chorus sound is played.

- 0 to 4.9 ms: In 0.1 ms steps
- 5.0 to 9.5 ms: In 0.5 ms steps
- 10 to 49 ms: In 1 ms steps
- 50 to 100 ms: In 2 ms steps

**`<Rate>` Chorus Rate — 0.05 Hz to 10.0 Hz**

This sets the cycle for the chorus sound undulations.

- 0.05 to 4.95 Hz: In 0.05 Hz steps
- 5.0 to 6.9 Hz: In 0.1 Hz steps
- 7.0 to 10.0 Hz: In 0.5 Hz steps

**`<Depth>` Chorus Depth — 0 to 127**

This sets the depth of the undulations of the chorus sound.

**`*<Balance>` Chorus Balance — D100:0E to D0:100E**

This sets the balance for the levels of the overdrive sound and the overdrive + chorus sound. A setting of "D100:0E" outputs only the overdrive sound, and a setting of "D0:100E" outputs overdrive + chorus sound.

**`<Level>` Output Level — 0 to 127**

This sets the overall level for the effect sound.

### ■ 27: OVERDRIVE -> FLANGER

With this type, the Overdrive is connected in series with the Flanger.

```text
Original --> Overdrive --> Flanger --> Ausgang
```

**`<Drive>` Drive — 0 to 127**

This sets the strength of the overdrive sound distortion.

**`*<Pan>` Overdrive Pan — L64 to 0 to 63R**

This sets the stereo position where the overdrive sound is output. L64 is leftmost, 0 is centered, and 63R is rightmost.

**`<Pre Dly>` Flanger Pre Delay — 0 ms to 100 ms**

This sets the interval from the time when the original sound is played until the time when the flanger sound is played.

- 0 to 4.9 ms: In 0.1 ms steps
- 5.0 to 9.5 ms: In 0.5 ms steps
- 10 to 49 ms: In 1 ms steps
- 50 to 100 ms: In 2 ms steps

## Seite 96 — OVERDRIVE -> FLANGER (Fortsetzung) · OVERDRIVE -> DELAY · DISTORTION -> CHORUS/FLANGER/DELAY · ENHANCER -> CHORUS

**`<Rate>` Flanger Rate — 0.05 Hz to 10.0 Hz**

This sets the cycle for the flanger undulations.

- 0.05 to 4.95 Hz: In 0.05 Hz steps
- 5.0 to 6.9 Hz: In 0.1 Hz steps
- 7.0 to 10.0 Hz: In 0.5 Hz steps

**`<Depth>` Flanger Depth — 0 to 127**

This sets the depth of the flanger undulations.

**`<Fbk>` Feedback — -98% to +98%**

This sets the amount of feedback for the flanger sound. "Feedback" refers to returning a portion of the output signal to the input signal. This sets the percentage of the in-phase or inverted-phase output signal (positive or negative value) that is returned to the input.

You can set a value from -98% to +98%, in steps of 2%. No feedback is applied when this is set to zero.

**`*<Balance>` Flanger Balance — D100:0E to D0:100E**

This sets the balance for the levels of the overdrive sound and the overdrive + flanger sound. A setting of "D100:0E" outputs only the overdrive sound, and a setting of "D0:100E" outputs overdrive + flanger sound.

**`<Level>` Output Level — 0 to 127**

This sets the overall level for the effect sound.

### ■ 28: OVERDRIVE -> DELAY

With this type, the Overdrive is connected in series with the Delay.

```text
Original --> Overdrive --> Delay --> Ausgang
```

**`<Drive>` Drive — 0 to 127**

This sets the strength of the overdrive sound distortion.

**`*<Pan>` Overdrive Pan — L64 to 0 to 63R**

This sets the stereo position where the overdrive sound is output. L64 is leftmost, 0 is centered, and 63R is rightmost.

**`<Delay>` Delay Time — 0 ms to 500 ms**

This sets the interval from the time when the original sound is played until the delayed sound is played.

- 0 to 4.9 ms: In 0.1 ms steps
- 5.0 to 9.5 ms: In 0.5 ms steps
- 10 to 39 ms: In 1 ms steps
- 40 to 290 ms: In 10 ms steps
- 300 to 500 ms: In 20 ms steps

**`<Fbk>` Delay Feedback — -98% to +98%**

This sets the amount of feedback for the delayed sound. "Feedback" refers to returning a portion of the output signal to the input signal. This sets the percentage of the in-phase or inverted-phase output signal (positive or negative value) that is returned to the input.

You can set a value from -98% to +98%, in steps of 2%. No feedback is applied when this is set to zero.

**`<HF Damp>` Delay HF Damp — 200/250/315/400/500/630/800/1000/1250/1600/2000/2500/3150/4000/5000/6300/8000 (200 Hz to 8 kHz), BYPASS**

This sets the frequency at which the high-frequency components of the reverb sound are cut off.

The degree to which the high-frequency components of a reverb sound are attenuated depends on the composition of surrounding walls. HF Damp (high-frequency damp) is a parameter which simulates this by attenuating the high-frequency components.

A lower cutoff frequency results in a sedate sound, while a higher frequency produces a brighter sound. When set to "BYPASS," no high-frequency components are cut off.

**`*<Balance>` Balance — D100:0E to D0:100E**

This sets the balance for the levels of the overdrive sound and the overdrive + delayed sound. A setting of "D100:0E" outputs only the overdrive sound, and a setting of "D0:100E" outputs overdrive + delayed sound.

**`<Level>` Output Level — 0 to 127**

This sets the overall level for the effect sound.

### ■ 29: DISTORTION -> CHORUS

With this type, Distortion is connected in series with the Chorus.

```text
Original --> Distortion --> Chorus --> Ausgang
```

* The parameters that you can set are the same as for "OVERDRIVE -> CHORUS."

### ■ 30: DISTORTION -> FLANGER

With this type, Distortion is connected in series with the Flanger.

```text
Original --> Distortion --> Flanger --> Ausgang
```

* The parameters that you can set are the same as for "OVERDRIVE -> FLANGER."

### ■ 31: DISTORTION -> DELAY

With this type, Distortion is connected in series with the Delay.

```text
Original --> Distortion --> Delay --> Ausgang
```

* The parameters that you can set are the same as for "OVERDRIVE -> DELAY."

### ■ 32: ENHANCER -> CHORUS

With this type, the Enhancer is connected in series with the Chorus.

## Seite 97 — ENHANCER -> CHORUS (Fortsetzung) · ENHANCER -> FLANGER · ENHANCER -> DELAY

```text
Original --> Enhancer --> Chorus --> Ausgang
```

**`*<Sens>` Sensitivity — 0 to 127**

This sets the depth to which the Enhancer is applied.

**`<Mix>` Mix Level — 0 to 127**

This sets the ratio for mixing the original sound with the generated harmonics.

**`<Pre Dly>` Chorus Pre Delay — 0 ms to 100 ms**

This sets the interval from the time when the original sound is played until the time when the chorus sound is played.

- 0 to 4.9 ms: In 0.1 ms steps
- 5.0 to 9.5 ms: In 0.5 ms steps
- 10 to 49 ms: In 1 ms steps
- 50 to 100 ms: In 2 ms steps

**`<Rate>` Chorus Rate — 0.05 Hz to 10.0 Hz**

This sets the cycle for the chorus sound undulations.

- 0.05 to 4.95 Hz: In 0.05 Hz steps
- 5.0 to 6.9 Hz: In 0.1 Hz steps
- 7.0 to 10.0 Hz: In 0.5 Hz steps

**`<Depth>` Chorus Depth — 0 to 127**

This sets the depth of the undulations of the chorus sound.

**`*<Balance>` Chorus Balance — D100:0E to D0:100E**

This sets the balance for the levels of the enhancer sound and the enhancer + chorus sound. A setting of "D100:0E" outputs only the enhancer sound, and a setting of "D0:100E" outputs enhancer + chorus sound.

**`<Level>` Output Level — 0 to 127**

This sets the overall level for the effect sound.

### ■ 33: ENHANCER -> FLANGER

With this type, the Enhancer is connected in series with the Flanger.

```text
Original --> Enhancer --> Flanger --> Ausgang
```

**`*<Sens>` Sensitivity — 0 to 127**

This sets the depth to which the Enhancer is applied.

**`<Mix>` Mix Level — 0 to 127**

This sets the ratio for mixing the original sound with the generated harmonics.

**`<Pre Dly>` Flanger Pre Delay — 0 ms to 100 ms**

This sets the interval from the time when the original sound is played until the time when the flanger sound is played.

- 0 to 4.9 ms: In 0.1 ms steps
- 5.0 to 9.5 ms: In 0.5 ms steps
- 10 to 49 ms: In 1 ms steps
- 50 to 100 ms: In 2 ms steps

**`<Rate>` Flanger Rate — 0.05 Hz to 10.0 Hz**

This sets the cycle for the flanger undulations.

- 0.05 to 4.95 Hz: In 0.05 Hz steps
- 5.0 to 6.9 Hz: In 0.1 Hz steps
- 7.0 to 10.0 Hz: In 0.5 Hz steps

**`<Depth>` Flanger Depth — 0 to 127**

This sets the depth of the flanger undulations.

**`<Fbk>` Flanger Feedback — -98% to +98%**

This sets the amount of feedback for the flanged sound. "Feedback" refers to returning a portion of the output signal to the input signal. This sets the percentage of the in-phase or inverted-phase output signal (positive or negative value) that is returned to the input.

You can set a value from -98% to +98%, in steps of 2%. No feedback is applied when this is set to zero.

**`*<Balance>` Flanger Balance — D100:0E to D0:100E**

This sets the balance for the levels of the enhancer sound and the enhancer + flanger sound. A setting of "D100:0E" outputs only the enhancer sound, and a setting of "D0:100E" outputs enhancer + flanger sound.

**`<Level>` Output Level — 0 to 127**

This sets the overall level for the effect sound.

### ■ 34: ENHANCER -> DELAY

With this type, the Enhancer is connected in series with the Delay.

```text
Original --> Enhancer --> Delay --> Ausgang
```

**`*<Sens>` Sensitivity — 0 to 127**

This sets the depth to which the Enhancer is applied.

**`<Mix>` Mix Level — 0 to 127**

This sets the ratio for mixing the original sound with the generated harmonics.

**`<Delay>` Delay Time — 0 ms to 500 ms**

This sets the interval from the time when the original sound is played until the delayed sound is played.

- 0 to 4.9 ms: In 0.1 ms steps
- 5.0 to 9.5 ms: In 0.5 ms steps
- 10 to 39 ms: In 1 ms steps
- 40 to 290 ms: In 10 ms steps
- 300 to 500 ms: In 20 ms steps

**`<Fbk>` Delay Feedback — -98% to +98%**

This sets the amount of feedback for the delayed sound. "Feedback" refers to returning a portion of the output signal to the input signal. This sets the percentage of the in-phase or inverted-phase output signal (positive or negative value) that is returned to the input.

You can set a value from -98% to +98%, in steps of 2%. No feedback is applied when this is set to zero.

**`<HF Damp>` Delay HF Damp — 200/250/315/400/500/630/800/1000/1250/1600/2000/2500/3150/4000/5000/6300/8000 (200 Hz to 8 kHz), BYPASS**

This sets the frequency at which the high-frequency components of the reverb sound are cut off.

The degree to which the high-frequency components of a reverb sound are attenuated depends on the composition of surrounding walls. HF Damp (high-frequency damp) is a parameter which simulates this by attenuating the high-frequency components.

A lower cutoff frequency results in a sedate sound, while a

## Seite 98 — ENHANCER -> DELAY (Fortsetzung) · CHORUS -> DELAY · FLANGER -> DELAY

higher frequency produces a brighter sound. When set to "BYPASS," no high-frequency components are cut off.

**`*<Balance>` Delay Balance — D100:0E to D0:100E**

This sets the balance for the levels of the enhancer sound and the enhancer + delayed sound. A setting of "D100:0E" outputs only the enhancer sound, and a setting of "D0:100E" outputs enhancer + delayed sound.

**`<Level>` Output Level — 0 to 127**

This sets the overall level for the effect sound.

### ■ 35: CHORUS -> DELAY

This type connects Chorus and Delay in series.

```text
Original --> Chorus --> Delay --> Ausgang
```

**`<Cho Dly>` Chorus Predelay — 0 ms to 100 ms**

This sets the interval from the time when the original sound is played until the time when the chorus sound is played.

- 0 to 4.9 ms: In 0.1 ms steps
- 5.0 to 9.5 ms: In 0.5 ms steps
- 10 to 49 ms: In 1 ms steps
- 50 to 100 ms: In 2 ms steps

**`<ChoRate>` Chorus Rate — 0.05 Hz to 10.0 Hz**

This sets the cycle for the chorus sound undulations.

- 0.05 to 4.95 Hz: In 0.05 Hz steps
- 5.0 to 6.9 Hz: In 0.1 Hz steps
- 7.0 to 10.0 Hz: In 0.5 Hz steps

**`<Cho Dpt>` Chorus Depth — 0 to 127**

This sets the depth of the undulations of the chorus sound.

**`*<Cho Bal>` Chorus Balance — D100:0E to D0:100E**

This sets the balance for the levels of the original sound and the chorus sound. A setting of "D100:0E" outputs only the original sound, and a setting of "D0:100E" outputs chorus sound only.

**`<Delay>` Delay Time — 0 ms to 500 ms**

This sets the interval from the time when the original sound is played until the delayed sound is played.

- 0 to 4.9 ms: In 0.1 ms steps
- 5.0 to 9.5 ms: In 0.5 ms steps
- 10 to 39 ms: In 1 ms steps
- 40 to 290 ms: In 10 ms steps
- 300 to 500 ms: In 20 ms steps

**`<Dly Fbk>` Delay Feedback — -98% to +98%**

This sets the amount of feedback for the delayed sound. "Feedback" refers to returning a portion of the output signal to the input signal. This sets the percentage of the in-phase or inverted-phase output signal (positive or negative value) that is returned to the input.

You can set a value from -98% to +98%, in steps of 2%. No feedback is applied when this is set to zero.

**`<HF Damp>` Delay HF Damp — 200/250/315/400/500/630/800/1000/1250/1600/2000/2500/3150/4000/5000/6300/8000 (200 Hz to 8 kHz), BYPASS**

This sets the frequency at which the high-frequency components of the reverb sound are cut off.

The degree to which the high-frequency components of a reverb sound are attenuated depends on the composition of surrounding walls. HF Damp (high-frequency damp) is a parameter which simulates this by attenuating the high-frequency components.

A lower cutoff frequency results in a sedate sound, while a higher frequency produces a brighter sound. When set to "BYPASS," no high-frequency components are cut off.

**`*<Delay Balance>` Delay Balance — D100:0E to D0:100E**

This sets the balance for the levels of the chorus sound and the chorus + delayed sound. A setting of "D100:0E" outputs only the chorus sound, and a setting of "D0:100E" outputs chorus + delayed sound.

**`<Level>` Output Level — 0 to 127**

This sets the overall level for the effect sound.

### ■ 36: FLANGER -> DELAY

This type connects the Flanger and Delay in series.

```text
Original --> Flanger --> Delay --> Ausgang
```

**`<Flg Dly>` Flanger Predelay — 0 ms to 100 ms**

This sets the interval from the time when the original sound is played until the time when the flanger sound is played.

- 0 to 4.9 ms: In 0.1 ms steps
- 5.0 to 9.5 ms: In 0.5 ms steps
- 10 to 49 ms: In 1 ms steps
- 50 to 100 ms: In 2 ms steps

**`<FlgRate>` Flanger Rate — 0.05 Hz to 10.0 Hz**

This sets the cycle for the flanger undulations.

- 0.05 to 4.95 Hz: In 0.05 Hz steps
- 5.0 to 6.9 Hz: In 0.1 Hz steps
- 7.0 to 10.0 Hz: In 0.5 Hz steps

**`<Flg Dpt>` Flanger Depth — 0 to 127**

This sets the depth of the flanger undulations.

**`<Flg Fbk>` Flanger Feedback — -98% to +98%**

This sets the amount of feedback for the flanger sound. "Feedback" refers to returning a portion of the output signal to the input signal. This sets the percentage of the in-phase or inverted-phase output signal (positive or negative value) that is returned to the input.

You can set a value from -98% to +98%, in steps of 2%. No feedback is applied when this is set to zero.

**`*<Flg Bal>` Flanger Balance — D100:0E to D0:100E**

This sets the balance for the levels of the original sound and the flanger sound. A setting of "D100:0E" outputs only the original sound, and a setting of "D0:100E" outputs flanger sound only.

**`<Delay>` Delay Time — 0 ms to 500 ms**

This sets the interval from the time when the original sound is played until the delayed sound is played.

- 0 to 4.9 ms: In 0.1 ms steps
- 5.0 to 9.5 ms: In 0.5 ms steps
- 10 to 39 ms: In 1 ms steps
- 40 to 290 ms: In 10 ms steps
- 300 to 500 ms: In 20 ms steps

**`<Dly Fbk>` Delay Feedback — -98% to +98%**

This sets the amount of feedback for the delayed sound. "Feedback" refers to returning a portion of the output signal to the input signal. This sets the percentage of the in-phase or inverted-phase output signal (positive or negative value) that is returned to the input.

You can set a value from -98% to +98%, in steps of 2%. No feedback is applied when this is set to zero.

## Seite 99 — FLANGER -> DELAY (Fortsetzung) · CHORUS -> FLANGER · CHORUS/DELAY · FLANGER/DELAY · CHORUS/FLANGER

**`<HF Damp>` Delay HF Damp — 200/250/315/400/500/630/800/1000/1250/1600/2000/2500/3150/4000/5000/6300/8000 (200 Hz to 8 kHz), BYPASS**

This sets the frequency at which the high-frequency components of the reverb sound are cut off.

The degree to which the high-frequency components of a reverb sound are attenuated depends on the composition of surrounding walls. HF Damp (high-frequency damp) is a parameter which simulates this by attenuating the high-frequency components.

A lower cutoff frequency results in a sedate sound, and a higher frequency produces a brighter sound. When set to "BYPASS," no high-frequency components are cut off.

**`*<Delay Balance>` Delay Balance — D100:0E to D0:100E**

This sets the balance for the levels of the flanger sound and the flanger + delayed sound. A setting of "D100:0E" outputs only the flanger sound, and a setting of "D0:100E" outputs flanger + delayed sound.

**`<Level>` Output Level — 0 to 127**

This sets the overall level for the effect sound.

### ■ 37: CHORUS -> FLANGER

This type connects the Chorus and Flanger in series.

```text
Original --> Chorus --> Flanger --> Ausgang
```

**`<Cho Dly>` Chorus Predelay — 0 ms to 100 ms**

This sets the interval from the time when the original sound is played until the time when the chorus sound is played.

- 0 to 4.9 ms: In 0.1 ms steps
- 5.0 to 9.5 ms: In 0.5 ms steps
- 10 to 49 ms: In 1 ms steps
- 50 to 100 ms: In 2 ms steps

**`<ChoRate>` Chorus Rate — 0.05 Hz to 10.0 Hz**

This sets the cycle for the chorus sound undulations.

- 0.05 to 4.95 Hz: In 0.05 Hz steps
- 5.0 to 6.9 Hz: In 0.1 Hz steps
- 7.0 to 10.0 Hz: In 0.5 Hz steps

**`<Cho Dpt>` Chorus Depth — 0 to 127**

This sets the depth of the undulations of the chorus sound.

**`*<Cho Bal>` Chorus Balance — D100:0E to D0:100E**

This sets the balance for the levels of the original sound and the chorus sound. A setting of "D100:0E" outputs only the original sound, and a setting of "D0:100E" outputs chorus sound only.

**`<Flg Dly>` Flanger Predelay — 0 ms to 100 ms**

This sets the interval from the time when the original sound is played until the time when the flanger sound is played.

- 0 to 4.9 ms: In 0.1 ms steps
- 5.0 to 9.5 ms: In 0.5 ms steps
- 10 to 49 ms: In 1 ms steps
- 50 to 100 ms: In 2 ms steps

**`<FlgRate>` Flanger Rate — 0.05 Hz to 10.0 Hz**

This sets the cycle for the flanger undulations.

- 0.05 to 4.95 Hz: In 0.05 Hz steps
- 5.0 to 6.9 Hz: In 0.1 Hz steps
- 7.0 to 10.0 Hz: In 0.5 Hz steps

**`<Flg Dpt>` Flanger Depth — 0 to 127**

This sets the depth of the flanger undulations.

**`<Flg Fbk>` Flanger Feedback — -98% to +98%**

This sets the amount of feedback for the flanger sound. "Feedback" refers to returning a portion of the output signal to the input signal. This sets the percentage of the in-phase or inverted-phase output signal (positive or negative value) that is returned to the input.

You can set a value from -98% to +98%, in steps of 2%. No feedback is applied when this is set to zero.

**`*<Flanger Balance>` Flanger Balance — D100:0E to D0:100E**

This sets the balance for the levels of the chorus sound and the chorus + flanger sound. A setting of "D100:0E" outputs only the chorus sound, and a setting of "D0:100E" outputs chorus + flanger sound.

**`<Level>` Output Level — 0 to 127**

This sets the overall level for the effect sound.

### ■ 38: CHORUS/DELAY

This type connects the Chorus and Delay in parallel.

```text
        --> Chorus --\
Original              > Mix --> Ausgang
        --> Delay   --/
```

* The parameters that you can set are the same as for "CHORUS -> DELAY." However, the Delay Balance setting determines the balance level for the original sound and the delayed sound.

### ■ 39: FLANGER/DELAY

This type connects the Flanger and Delay in parallel.

```text
        --> Flanger -\
Original             > Mix --> Ausgang
        --> Delay   --/
```

* The parameters that you can set are the same as for "FLANGER -> DELAY." However, the Delay Balance setting determines the balance level for the original sound and the delayed sound.

### ■ 40: CHORUS/FLANGER

This type connects the Chorus and Flanger in parallel.

```text
        --> Chorus --\
Original             > Mix --> Ausgang
        --> Flanger --/
```

* The parameters that you can set are the same as for "CHORUS -> FLANGER." However, the Flanger Balance setting determines the balance level for the original sound and the flanger sound.

---

## Anmerkungen zur Transkription (1)–(9)

- **(1)** Die Kapiteltitelseite S. 83 („Chapter 5 — Multi-Effector EFX") wurde als Kontext vorangestellt; die angefragten Transkriptionsseiten sind 84–99. Am Ende von S. 99 endet die Parameterliste aller 40 EFX-Typen; auf S. 100 folgt die Effect-Routing-Übersichtsgrafik.
- **(2)** SPECTRUM (Nr. 5): Der Einleitungssatz ist im Scan „The sounds are set with Bands 1 to 6." — es folgen aber acht Bänder (Band 1–8, wie auch in der Rolandschen Parameterkarte und beim JV-2080/JV-1010). Vermutlich ein Tippfehler des Originalmanuals („1 to 8"); wie gedruckt transkribiert.
- **(3)** STEREO-EQ (Nr. 1): Für Peaking 1/2 Q liest die OCR „0.5/1.0/2.0/4.0/9.0". Die JV-1010-Referenz (gleiche EFX-Sektion) und das JV-2080-Manual nennen „0.5/1.0/2.0/4.0/8.0"; das letzte „9.0" ist wahrscheinlich ein OCR-Fehlleser (8→9). Wie gescannt transkribiert.
- **(4)** Auf S. 87–88 hat die Texterkennung die Druckerscheinungsbild-Klammern als HTML-artige Tags fehlinterpretiert (z. B. `<attack> … </attack>`, `<post gain="">`, `<pre bly="">`, `<chorate>`, `<cho dpt="">`). Diese wurden auf die Originalnotation normalisiert: `<Attack>`, `<Post Gain>`, `<Pre Dly>`, `<ChoRate>`, `<Cho Dpt>`, `<TrmRate>`, `<Trm Sep>` usw.
- **(5)** TREMOLO-CHORUS (Nr. 12): Der Parameter `<Phase>` ist im Scan als „Chorus Phase" beschriftet. In der Roland-seitig verifizierten Parameterkarte gehört der Phasenparameter (0–180°, Rohbereich 0–90) hier jedoch zum Tremolo-Zweig („Tremolo Phase"); ein separater Chorus-Phase-Parameter existiert bei diesem Typ nicht. Wie gedruckt transkribiert.
- **(6)** Seite 90 ist im Scan stark unvollständig: Nach dem Feedback-Parameter von STEP-FLANGER bricht der Text ab; die OCR liefert nur Bruchstücke (Rate-Schritte, Depth, Feedback, Phase). Die fehlenden Teile wurden rekonstruiert und mit (6) markiert: (a) STEP-FLANGER: `*<Step Rate>` (zwischen Feedback und Phase; laut Einleitungstext auf Notenlängen/MIDI-Clock synchronisierbar — die genaue gedruckte Darstellung des Wertebereichs ist nicht rekonstruierbar) sowie der Standardabschluss Low Gain/High Gain/Balance/Level. Ein Filter/Cutoff-Parameter existiert bei diesem Typ laut Parameterkarte nicht. (b) STEREO-DELAY (Nr. 17): Überschrift, Beschreibung und Parameterliste bis HF Damp fehlen komplett im Scan; rekonstruiert über die parametergenaue Karte (Feedback Mode NORMAL/CROSS, Delay Time Left/Right 0–500 ms mit Notenwerte-Synchronisation, Feedback Phase Left/Right NORMAL/INVERSE, Feedback −98 bis +98 %, HF Damp) und den auf S. 91 erhaltenen Rest (Low Gain, High Gain, Balance, Level). Beschreibungstexte der Einzelparameter sind der Familientradition (MODULATION-DELAY, TRIPLE-TAP-DELAY) nachgebildet; die Blockdiagramme der Vorlage zeigen je Kanal Delay → EQ mit Feedback-Schleife.
- **(7)** TRIPLE-/QUADRUPLE-TAP-DELAY: Die Delayzeiten sind im Original zusätzlich als Notenwerte einstellbar (Synchronisation mit internem Clock oder MIDI-Clock über den Systemparameter Clock Source, S. 66/67). Im Scan sind die gedruckten Notensymbole unleserlich (auf S. 92 als Formel-Salat erkannt); die Notenwerte-Liste selbst wird daher nicht wiedergegeben.
- **(8)** QUADRUPLE-TAP-DELAY: Die Stereopositionen der Delay-Sounds 1–4 (Original: Übersichtsgrafik rechts) wurden anhand der Abbildung als 1 = ganz rechts, 2 = halbrechts, 3 = halblinks, 4 = ganz links aufgenommen.
- **(9)** TIME-CONTROL-DELAY: Der Wertebereich des Output Pan ist im Scan als „63R to 0 to L64" erkannt; laut Beschreibungstext („L64 is leftmost … 63R is rightmost") und Familientradition korrekt „L64 to 0 to 63R".

**Verwendete Gegenquellen:** Roland-seitig verifizierte, parametergenaue Karte der 40 JV-EFX-Typen inkl. Wertebereichen und Steuerzielen (sigma/integral, „foreign-fx-map", gegen Rolands eigene XV/INTEGRA-Konvertierungen bestätigt), JV-1010-Editor-Quelltext (JVSYSEX, EfxAlgorithms — JV-1010 besitzt die identische EFX-Sektion) sowie das Inhaltsverzeichnis des Manuals (Identität von Effekt 17 als STEREO-DELAY).


## EFXCTRL1/2 parameters per effect type

This chapter describes which EFX parameters are controlled by the EFXCTRL1/2 parameters.

|  # | Type                 | EFXCTRL1                  | EFXCTRL2                  |
| -: | :------------------- | :------------------------ | :------------------------ |
|  1 | STEREO-EQ            | Level                     | ---                       |
|  2 | OVERDRIVE            | Drive                     | Pan                       |
|  3 | DISTORTION           | Drive                     | Pan                       |
|  4 | PHASER               | Manual                    | Rate                      |
|  5 | SPECTRUM             | Pan                       | Level                     |
|  6 | ENHANCER             | Sens                      | Mix                       |
|  7 | AUTO-WAH             | Rate                      | Manual                    |
|  8 | ROTARY               | Speed                     | Level                     |
|  9 | COMPRESSOR           | Pan                       | Level                     |
| 10 | LIMITER              | Pan                       | Level                     |
| 11 | HEXA-CHORUS          | Rate                      | Balance                   |
| 12 | TREMOLO-CHORUS       | TrmRate                   | Balance                   |
| 13 | SPACE-D              | Rate                      | Balance                   |
| 14 | STEREO-CHORUS        | Rate                      | Balance                   |
| 15 | STEREO-FLANGER       | Rate                      | Fbk                       |
| 16 | STEP-FLANGER         | StpRate                   | Fbk                       |
| 17 | STEREO-DELAY         | Fbk                       | Balance                   |
| 18 | MODULATION-DELAY     | Rate                      | Balance                   |
| 19 | TRIPLE-TAP-DELAY     | Fbk                       | Balance                   |
| 20 | QUADRUPLE-TAP-DELAY  | Fbk                       | Balance                   |
| 21 | TIME-CONTROL-DELAY   | Delay                     | Fbk                       |
| 22 | 2VOICE-PITCH-SHIFTER | CoarseA                   | CoarseB                   |
| 23 | FBK-PITCH-SHIFTER    | Coarse                    | Fbk                       |
| 24 | REVERB               | Time                      | Balance                   |
| 25 | GATE-REVERB          | Balance                   | Level                     |
| 26 | OVERDRIVE->CHORUS    | Pan                       | Balance                   |
| 27 | OVERDRIVE->FLANGER   | Pan                       | Balance                   |
| 28 | OVERDRIVE->DELAY     | Pan                       | Balance                   |
| 29 | DISTORTION->CHORUS   | Pan                       | Balance                   |
| 30 | DISTORTION->FLANGER  | Pan                       | Balance                   |
| 31 | DISTORTION->DELAY    | Pan                       | Balance                   |
| 32 | ENHANCER->CHORUS     | Sens                      | Balance                   |
| 33 | ENHANCER->FLANGER    | Sens                      | Balance                   |
| 34 | ENHANCER->DELAY      | Sens                      | Balance                   |
| 35 | CHORUS->DELAY        | Cho Bal                   | Dly Bal                   |
| 36 | FLANGER->DELAY       | Flg Bal                   | Dly Bal                   |
| 37 | CHORUS->FLANGER      | Cho Bal                   | Flg Bal                   |
| 38 | CHORUS/DELAY         | Cho Bal                   | Dly Bal                   |
| 39 | FLANGER/DELAY        | Flg Bal                   | Dly Bal                   |
| 40 | CHORUS/FLANGER       | Cho Bal                   | Flg Bal                   |
