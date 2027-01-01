import { existsSync } from "node:fs";
import { join } from "node:path";

export const soundFont = join(__dirname, "../data/qwen.sf2");
export const hasSoundFont = existsSync(soundFont);
export const subdivisions = [2, 3, 4, 6, 8];
export const opusBitrate = 192;
export const maxSongBytes = 10 * 1024 * 1024;

// Zero-based General MIDI programs.
export const programs: Record<string, number> = {
    guitar: 25,
    nylon_guitar: 24,
    jazz_guitar: 26,
    clean_guitar: 27,
    muted_guitar: 28,
    overdrive_guitar: 29,
    distorted_guitar: 30,
    guitar_harmonics: 31,
    acoustic_bass: 32,
    bass: 33,
    pick_bass: 34,
    fretless_bass: 35,
    slap_bass: 36,
    synth_bass: 38,
    piano: 0,
    electric_piano: 4,
    harpsichord: 6,
    organ: 18,
    church_organ: 19,
    accordion: 21,
    harmonica: 22,
    violin: 40,
    viola: 41,
    cello: 42,
    double_bass: 43,
    pizzicato: 45,
    harp: 46,
    timpani: 47,
    strings: 48,
    choir: 52,
    trumpet: 56,
    trombone: 57,
    french_horn: 60,
    saxophone: 66,
    oboe: 68,
    clarinet: 71,
    flute: 73,
    square: 80,
    saw: 81,
    pad: 89,
    sitar: 104,
    banjo: 105,
    marimba: 12,
    bell: 14,
    pluck: 107
};

export const kits: Record<string, number> = {
    drums: 0,
    rock_drums: 16,
    electronic_drums: 24,
    jazz_drums: 32,
    brush_drums: 40
};

export const instruments = hasSoundFont
    ? [...Object.keys(programs), ...Object.keys(kits), "sine", "triangle"]
    : [
          "sine",
          "triangle",
          "square",
          "saw",
          "pluck",
          "bell",
          "piano",
          "organ",
          "strings",
          "guitar",
          "bass",
          "flute",
          "drums"
      ];
