// Checks that every dictionary in src/i18n matches English: the same keys, the
// same {placeholders} in each, and no empty text. Run: npm run check:i18n
//
// Node strips the types itself (22.18+ or 23.6+); the hook below only adds the
// ".ts" that the app's bundler lets imports leave out.
import { readdirSync } from 'node:fs'
import { registerHooks } from 'node:module'

registerHooks({
  resolve(specifier, context, nextResolve) {
    const extensionless = specifier.startsWith('.') && !/\.\w+$/.test(specifier)
    return nextResolve(extensionless ? `${specifier}.ts` : specifier, context)
  },
})

const dir = new URL('../src/i18n/', import.meta.url)
const load = async (language) => (await import(new URL(`${language}.ts`, dir))).default
// Every file beside index.ts is a language, so a new one is checked too.
const languages = readdirSync(dir)
  .filter((file) => file.endsWith('.ts') && file !== 'index.ts')
  .map((file) => file.slice(0, -'.ts'.length))

const en = await load('en')
const keys = Object.keys(en)
const placeholders = (text) => [...new Set(text.match(/\{\w+\}/g))].sort().join(' ') || 'none'
const problems = []

for (const language of languages) {
  const dictionary = language === 'en' ? en : await load(language)
  const report = (key, problem) => problems.push(`${language}: ${key}: ${problem}`)

  for (const key of keys) if (!Object.hasOwn(dictionary, key)) report(key, 'missing')
  for (const [key, text] of Object.entries(dictionary)) {
    if (!Object.hasOwn(en, key)) report(key, 'not in en')
    if (typeof text !== 'string' || !text.trim()) report(key, 'empty')
    else if (Object.hasOwn(en, key) && placeholders(text) !== placeholders(en[key])) {
      report(key, `placeholders are ${placeholders(text)}, en has ${placeholders(en[key])}`)
    }
  }
}

if (problems.length) {
  console.error(problems.join('\n'))
  console.error(`i18n check failed: ${problems.length} problem(s)`)
  process.exitCode = 1
} else {
  console.log(`i18n check passed: ${keys.length} keys in ${languages.join(', ')}`)
}
