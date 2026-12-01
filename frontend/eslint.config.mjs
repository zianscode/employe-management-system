import withNuxt from './.nuxt/eslint.config.mjs'

export default withNuxt(
  { ignores: ['shared/types/api-schema.ts'] },
  { rules: { 'vue/multi-word-component-names': 'off' } }
)
