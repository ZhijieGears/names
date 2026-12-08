// Differential reference for the readings of parsePersonNames in Chinese: pinyin-pro 3.29.5
// (https://github.com/zh-lx/pinyin-pro) with surname: 'head' on the value of every case of
// tests/cases/parsePersonNames.json that asks for a reading of a name in Han characters, one vector per case in the
// same order, written to tests/sources/pinyin-pro/readings.json, which sources_test.go compares with the Gear's
// reading. Run from this directory after npm ci: node vectors.mjs ../../../tests/cases/parsePersonNames.json >
// ../../../tests/sources/pinyin-pro/readings.json
import { readFileSync } from 'node:fs';
import { pinyin } from 'pinyin-pro';

const pkg = JSON.parse(readFileSync('node_modules/pinyin-pro/package.json', 'utf8'));
const cases = JSON.parse(readFileSync(process.argv[2], 'utf8')).cases
  .filter((c) => c.params.reading && /^\p{Script=Han}+( \p{Script=Han}+)?$/u.test(c.value));
const vectors = cases.map((c) => ({
  value: c.value,
  params: c.params,
  syllables: pinyin(c.value.replace(' ', ''), {
    surname: 'head', type: 'array', toneType: c.params.tones === false ? 'none' : 'symbol',
  }),
}));
const reference = {
  name: 'pinyin-pro', version: pkg.version, runtime: `Node.js ${process.versions.node}`,
  settings: "pinyin(value without spaces, {surname: 'head', type: 'array'}), toneType none when the case asks for no tones",
};
process.stdout.write(`${JSON.stringify({ reference, vectors }, null, 1)}\n`);
