/**
 * The Liquidware Spark design system.
 *
 * TypeScript surface: the preset definition and the factory that builds it against the
 * consuming application's own PrimeNG (see `createSparkPreset` for why it is a factory).
 *
 * The CSS half is imported by path — `@liquidware/spark-ui/tokens.css` and
 * `.../fonts.css` — because a stylesheet has no business going through a module graph.
 */
export { SPARK_PRESET_DEFINITION, createSparkPreset } from './spark.preset';
