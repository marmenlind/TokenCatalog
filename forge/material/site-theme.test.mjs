import test from "node:test";
import assert from "node:assert/strict";
import { readFile } from "node:fs/promises";
import { Hct, argbFromHex } from "@material/material-color-utilities";
import { siteTheme } from "./site-theme.mjs";
import { config as brandConfig, materialTheme } from './brand/theme.mjs';
import { compile } from "../build-tokens.mjs";

test("site palette follows appearance and aliases without modifying captured tokens", async () => {
  const token = value => ({ $type: "color", $value: value });
  const source = { md: { sys: { color: { primary: token("{md.ref.palette.secondary90}") } }, ref: { palette: { secondary90: token({ colorSpace: "srgb", components: [1, 0, 0], alpha: 1 }) } }, comp: { example: token("{md.sys.color.primary}") } } };
  source.md.sys.color["surface-tint-color"] = structuredClone(source.md.sys.color.primary);
  source.md.ref.palette.black = token({ colorSpace: "srgb", components: [0, 0, 0], alpha: 1 });
  source.md.ref.palette.white = token({ colorSpace: "srgb", components: [1, 1, 1], alpha: 1 });
  source.md.ref.palette["blue-variant40"] = token({ colorSpace: "srgb", components: [0, 0, 1], alpha: 1 });
  const before = structuredClone(source);
  const config = JSON.parse(await readFile("forge/material/site-theme.json", "utf8"));
  const values = [];
  const surfaceTints = new Map();
  for (const theme of ["light", "dark"]) for (const contrast of ["default", "medium", "high"]) {
    const { values: css } = await compile(siteTheme(source, { theme, contrast }, config));
    for (const name of Object.keys(brandConfig.extensions)) {
      assert.match(css[`catalog-color-${name}`], /^#[0-9a-f]{6}$/i, "extensions must reach the compiled CSS");
    }
    assert.equal(css["md-ref-palette-secondary90"], "#d8e4f0");
    assert.match(css["md-sys-color-error-container"], /^#[0-9a-f]{6}$/i);
    assert.match(css["md-sys-color-on-error-container"], /^#[0-9a-f]{6}$/i);
    assert.equal(css["md-comp-example"], css["md-sys-color-primary"]);
    if (!surfaceTints.has(theme)) surfaceTints.set(theme, css["md-sys-color-surface-tint-color"]);
    assert.equal(css["md-sys-color-surface-tint-color"], surfaceTints.get(theme));
    assert.equal(css["md-ref-palette-black"], "#000000");
    assert.equal(css["md-ref-palette-white"], "#ffffff");
    assert.equal(css["md-ref-palette-blue-variant40"], "#0000ff");
    const primaryHue = Hct.fromInt(argbFromHex(css["md-sys-color-primary"])).hue;
    assert.ok(Math.abs(primaryHue - brandConfig.palettes.primary.hue) < 5, "primary follows the shared blue palette at every contrast");
    assert.equal(css['md-sys-color-primary'], materialTheme({theme,contrast}).roles.primary);
    values.push(css["md-sys-color-primary"]);
  }
  assert.equal(new Set(values).size, 6);
  assert.deepEqual(source, before);
});

test('site scheme changes spring values without changing download input or component aliases', () => {
  const source = {md:{sys:{color:{},motion:{spring:{fast:{spatial:{damping:{$type:'number',$value:.9},stiffness:{$type:'number',$value:1400}}}}}},ref:{palette:{}},comp:{example:{$type:'number',$value:'{md.sys.motion.spring.fast.spatial.damping}'}}}};
  const motion = {$extensions:{'dev.tokencatalog.export':{context:{'Motion scheme':'Expressive'}}},md:{sys:{motion:{spring:{fast:{spatial:{damping:{$type:'number',$value:.6},stiffness:{$type:'number',$value:800}}}}}}}};
  const config={primary:'#6750a4',secondary:'#5d5d74',motionScheme:'Expressive'};
  const themed=siteTheme(source,{theme:'light',contrast:'default'},config,motion);
  assert.equal(themed.md.sys.motion.spring.fast.spatial.damping.$value,.6);
  assert.equal(source.md.sys.motion.spring.fast.spatial.damping.$value,.9);
  assert.equal(themed.md.comp.example.$value,source.md.comp.example.$value);
  assert.throws(()=>siteTheme(source,{theme:'light',contrast:'default'},{...config,motionScheme:'Standard'},motion),/context mismatch/);
});
