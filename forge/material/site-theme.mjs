import { materialTheme } from './brand/theme.mjs';

// Customize only the app's build input. Public exports retain captured values.
export function siteTheme(document, appearance, { motionScheme }, motionDocument) {
  const generated = materialTheme(appearance);
  const { extensions } = generated;
  const themed = structuredClone(document);
  if (motionDocument) {
    if (motionDocument.$extensions?.["dev.tokencatalog.export"]?.context?.["Motion scheme"] !== motionScheme) throw new Error("Site motion context mismatch");
    themed.md.sys.motion.spring = structuredClone(motionDocument.md.sys.motion.spring);
  }
  // Tonal error buttons need this pair even in captures without error containers.
  for (const name of ["error-container", "on-error-container"]) {
    themed.md.sys.color[name] ??= { $type: "color" };
  }
  for (const [name, hex] of Object.entries(generated.values)) {
    const target = name.startsWith('md.sys.color.') ? themed.md.sys.color : themed.md.ref.palette;
    const key = name.split('.').at(-1);
    const token = target[key] ??= { $type: 'color' };
    (token.$root ?? token).$value = { colorSpace: 'srgb', components: [1, 3, 5].map(index => parseInt(hex.slice(index, index + 2), 16) / 255), alpha: 1 };
  }
  // Decorative extensions belong to the catalog theme, never the source export.
  themed.catalog = { color: {} };
  for (const [name, hex] of Object.entries(extensions)) {
    if (!/^[a-z]+$/.test(name)) throw new Error("Invalid site color extension name");
    themed.catalog.color[name] = {
      $type: "color",
      $value: { colorSpace: 'srgb', components: [1, 3, 5].map(index => parseInt(hex.slice(index, index + 2), 16) / 255), alpha: 1 },
    };
  }
  return themed;
}
