/**
 * The Liquidware Spark design system, as a PrimeNG preset.
 *
 * Source of truth: the Spark Liquidware style guide baseline
 * (`!SparkStandards\Spark Liquidware style guide baseline\_ds\liquidware-ui-…`), whose
 * `colors_and_type.css` is itself extracted from Stratusphere UX.
 *
 * # Why this file is the centre of the system
 *
 * PrimeNG emits every token in this preset as a CSS custom property — `--p-primary-600`,
 * `--p-surface-800`, `--p-text-color` and the rest. That is what makes a shared preset
 * different in kind from a shared stylesheet: a consuming application does not have to
 * remember to USE the tokens, because the components it renders are already made of them.
 *
 * It also means the token NAMES are the standard's own. Two Spark tools that both install
 * this preset cannot disagree about what `--p-primary-600` is, and the adherence lint in
 * `lint/adherence.oxlintrc.json` can be run against either of them — it checks for these
 * names. A project that renames them into a private dialect (`--lw-primary`, `--fsu-good`)
 * gets the same pixels and loses both properties.
 *
 * # Provenance of the values
 *
 * Primary is the brand blue: 500 is the base, and the ACTION colour is 600 with hover 700
 * and active 800 — the baseline is explicit about that split, and it is the single most
 * commonly got-wrong thing in the system. Surface is Tailwind "zinc". Radii are the PrimeNG
 * scale plus a `2xl` the baseline needs and PrimeNG does not ship, with `sm` on fields and
 * buttons, `lg` on cards and `2xl` on the login panel. Form-field padding is what produces
 * 32px controls at the 14px root.
 */
const brand = {
  50: '#f2f8fc',
  100: '#c2ddef',
  200: '#91c2e2',
  300: '#61a8d5',
  400: '#308dc9',
  500: '#0072bc',
  600: '#0061a0',
  700: '#005084',
  800: '#003f67',
  900: '#002e4b',
  950: '#001d2f',
};

const zinc = {
  0: '#ffffff',
  50: '#fafafa',
  100: '#f4f4f5',
  200: '#e4e4e7',
  300: '#d4d4d8',
  400: '#a1a1aa',
  500: '#71717a',
  600: '#52525b',
  700: '#3f3f46',
  800: '#27272a',
  900: '#18181b',
  950: '#09090b',
};

export const SPARK_PRESET_DEFINITION = {
  primitive: {
    blue: brand,
    zinc,
    // The baseline's scale is none · xs · sm · md · lg · xl · 2xl, and the style guide
    // spends `2xl` on the login panel by name. PrimeNG's own scale stops at `xl`, so `2xl`
    // is an ADDED key rather than an override — the token system emits any primitive it is
    // given, so it arrives as `--p-border-radius-2xl` alongside the rest.
    //
    // Do not be tempted to spell 2xl as `xl` because PrimeNG happens to have a slot free.
    // That is how `--radius-xl` came to read 1rem when the baseline says 0.75rem, and it
    // puts two values behind one name for everything downstream.
    borderRadius: {
      none: '0',
      xs: '0.125rem',
      sm: '0.25rem',
      md: '0.375rem',
      lg: '0.5rem',
      xl: '0.75rem',
      '2xl': '1rem',
    },
  },
  semantic: {
    primary: brand,
    focusRing: { width: '2px', style: 'solid', color: '{primary.300}', offset: '1px' },
    formField: {
      paddingX: '0.5rem',
      paddingY: '0.25rem',
      borderRadius: '{border.radius.sm}',
    },
    colorScheme: {
      light: {
        surface: zinc,
        primary: {
          color: '{primary.600}',
          contrastColor: '#ffffff',
          hoverColor: '{primary.700}',
          activeColor: '{primary.800}',
        },
        highlight: {
          background: '#cdeefd',
          focusBackground: '#cdeefd',
          color: '{surface.900}',
          focusColor: '{surface.900}',
        },
        content: {
          background: '{surface.50}',
          borderColor: '{surface.300}',
        },
        text: {
          color: '{surface.800}',
          hoverColor: '{surface.900}',
          mutedColor: '{surface.500}',
          hoverMutedColor: '{surface.600}',
        },
      },
      dark: {
        surface: zinc,
        primary: {
          color: '{primary.500}',
          contrastColor: '#ffffff',
          hoverColor: '{primary.400}',
          activeColor: '{primary.300}',
        },
        highlight: {
          background: '{primary.900}',
          focusBackground: '{primary.900}',
          color: '{surface.0}',
          focusColor: '{surface.0}',
        },
        content: {
          background: '{surface.950}',
          borderColor: '{surface.700}',
        },
        text: {
          color: '{surface.100}',
          hoverColor: '{surface.0}',
          mutedColor: '{surface.400}',
          hoverMutedColor: '{surface.300}',
        },
      },
    },
  },
  /**
   * Component-level overrides.
   *
   * `card.root.background` is here because it is the one token the baseline names that
   * PrimeNG emits from its COMPONENT layer rather than from the semantic layer — Aura
   * defaults it to `{content.background}`, which is right in light and wrong in dark. The
   * baseline's dark card is translucent: a primary-600 tint at 20% over the hex texture,
   * and that is a visible part of the product's dark mode, not a detail.
   *
   * Stating it here rather than in `tokens.css` keeps the single-source rule intact. The
   * guide uses `--p-card-background` about thirty-five times, so it also has to be
   * guaranteed rather than inherited by luck from whichever components an app happens to
   * render.
   */
  components: {
    card: {
      colorScheme: {
        light: {
          root: { background: '{surface.50}' },
        },
        dark: {
          root: { background: 'color-mix(in srgb, {primary.600}, transparent 80%)' },
        },
      },
    },
  },
} as const;

/**
 * Build the PrimeNG preset, using the CONSUMER's copy of PrimeNG.
 *
 * # Why this is a factory rather than a finished preset
 *
 * The obvious shape is for this package to `import { definePreset } from '@primeuix/themes'`
 * and export the result. It does not work, and the reason is worth knowing before anyone
 * tries again: while the package is consumed by path (`file:../../spark-ui`), npm links it,
 * and Node resolves a linked package's own imports from where the package REALLY lives — not
 * from the application that linked it. `@primeuix/themes` is in the application's
 * `node_modules`, so the import fails to resolve at build time.
 *
 * Installing PrimeNG here as well would fix the resolution and introduce a second copy of
 * the theme runtime, which is worse: two Aura presets in one bundle, and a version skew
 * nobody would notice until a component looked wrong.
 *
 * So this package ships the DEFINITION — data, no imports, nothing to resolve — and the
 * application passes in its own `definePreset` and `Aura`. The generic keeps the
 * application's own types, so nothing is lost to `unknown` at the call site.
 *
 *     import { definePreset } from '@primeuix/themes';
 *     import Aura from '@primeuix/themes/aura';
 *     import { createSparkPreset } from '@liquidware/spark-ui';
 *
 *     const SparkPreset = createSparkPreset(definePreset, Aura);
 */
export function createSparkPreset<T>(
  // PrimeNG's own signature is generic over its Preset type, which this package cannot see
  // and deliberately does not depend on. The consumer's return type is preserved through T,
  // so nothing is lost to `unknown` at the call site.
  // eslint-disable-next-line @typescript-eslint/no-explicit-any
  definePreset: (...args: any[]) => T,
  aura: unknown,
): T {
  return definePreset(aura, SPARK_PRESET_DEFINITION);
}
