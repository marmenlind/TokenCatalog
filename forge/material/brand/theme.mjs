import { DynamicScheme, Hct, MaterialDynamicColors, SchemeTonalSpot, TonalPalette, argbFromHex, hexFromArgb } from '@material/material-color-utilities';
import config from './theme.json' with { type: 'json' };

export { config };
export const contrastLevels = { default: 0, medium: 0.5, high: 1 };
const kebab = name => name.replace(/[A-Z]/g, character => '-' + character.toLowerCase());

/** Generate all Material color roles. No role values or contrast overrides. */
export function materialTheme({ theme = 'light', contrast = 'default' } = {}) {
  if (!['light', 'dark'].includes(theme) || !(contrast in contrastLevels)) throw new Error('Unknown Lindstruct appearance');
  const source = Hct.fromInt(argbFromHex(config.sourceColor));
  const defaults = new SchemeTonalSpot(source, theme === 'dark', contrastLevels[contrast]);
  const palettes = Object.fromEntries(Object.entries(config.palettes).map(([name, value]) => [name, TonalPalette.fromHueAndChroma(value.hue, value.chroma)]));
  const scheme = new DynamicScheme({
    sourceColorArgb: source.toInt(), isDark: defaults.isDark, variant: defaults.variant,
    contrastLevel: defaults.contrastLevel, primaryPalette: palettes.primary,
    secondaryPalette: palettes.secondary, tertiaryPalette: palettes.tertiary,
    neutralPalette: defaults.neutralPalette, neutralVariantPalette: defaults.neutralVariantPalette,
  });
  Object.assign(palettes, { neutral: scheme.neutralPalette, 'neutral-variant': scheme.neutralVariantPalette, error: scheme.errorPalette });
  const roles = Object.fromEntries(Object.entries(MaterialDynamicColors).filter(([, color]) => typeof color?.getArgb === 'function').map(([name, color]) => [kebab(name), hexFromArgb(color.getArgb(scheme))]));
  const values = Object.fromEntries(Object.entries(roles).map(([name, value]) => ['md.sys.color.' + name, value]));
  // Older captured component definitions use this spelling of surface tint.
  values['md.sys.color.surface-tint-color'] = roles['surface-tint'];
  for (const [name, palette] of Object.entries(palettes)) for (let tone = 0; tone <= 100; tone++) values[`md.ref.palette.${name}${tone}`] = hexFromArgb(palette.tone(tone));
  values['md.ref.palette.black'] = '#000000';
  values['md.ref.palette.white'] = '#ffffff';
  const extensions = Object.fromEntries(Object.entries(config.extensions).map(([name, extension]) => [name, hexFromArgb(palettes[extension.palette].tone(extension[theme === 'dark' ? 'darkTone' : 'lightTone']))]));
  return { scheme, roles, values, extensions };
}
