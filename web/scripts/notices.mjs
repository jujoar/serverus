// Writes ../THIRD_PARTY_NOTICES.txt: the license texts of everything that ships
// inside Serverus.exe. Run after a dependency or toolchain change: npm run notices
//
// Both lists come from the builds themselves (go list, and the modules and CSS
// banner of the Vite bundle), and every text is copied from the installed
// package, changing only its line endings.
import { execFileSync } from 'node:child_process'
import { existsSync, readdirSync, readFileSync, writeFileSync } from 'node:fs'
import { join } from 'node:path'
import { fileURLToPath } from 'node:url'
import { build } from 'vite'

const web = fileURLToPath(new URL('..', import.meta.url))
const root = join(web, '..')
// The viewer (src/views/settings/LicenseTexts.tsx) splits the file at these.
const RULE = '='.repeat(78)
const LICENSE_FILE = /^(licen[cs]e|copying|notice|patents)/i
// License files for parts of a module that are not in the binary.
const NOT_SHIPPED = { 'modernc.org/memory': ['LICENSE-LOGO'], 'modernc.org/sqlite': ['LICENSE-SQLITE_VEC'] }

const read = (...path) => readFileSync(join(...path), 'utf8').replace(/^\uFEFF/, '').replace(/\r\n?/g, '\n').trimEnd()

function licenseFiles(dir, name) {
  const files = readdirSync(dir).filter((f) => LICENSE_FILE.test(f) && !NOT_SHIPPED[name]?.includes(f)).sort()
  if (!files.length) throw new Error(`no license file for ${name} in ${dir}`)
  return files.map((file) => [file, read(dir, file)])
}

// The same target as scripts/build.ps1.
const env = { ...process.env, GOOS: 'windows', GOARCH: 'amd64', CGO_ENABLED: '0' }
const go = (...args) => execFileSync('go', args, { cwd: root, env, encoding: 'utf8' }).trim()

function goComponents() {
  const goroot = go('env', 'GOROOT')
  const found = [[`Go ${go('env', 'GOVERSION').replace(/^go/, '')}: runtime and standard library`, licenseFiles(goroot, 'Go')]]
  const lines = (format) => [...new Set(go('list', '-deps', '-f', format, './cmd/serverus').split('\n').filter(Boolean))].sort()

  // golang.org/x code that the standard library carries inside itself.
  const versions = read(goroot, 'src/vendor/modules.txt')
  const vendored = lines('{{if .Standard}}{{.ImportPath}}{{end}}').flatMap((p) => p.match(/^vendor\/(golang\.org\/x\/[^/]+)/)?.[1] ?? [])
  for (const name of new Set(vendored)) {
    const version = versions.match(new RegExp(`^# ${name} (\\S+)`, 'm'))[1]
    found.push([`${name} ${version} (inside the Go standard library)`, licenseFiles(join(goroot, 'src/vendor', name), name)])
  }

  for (const line of lines('{{if and .Module (not .Module.Main)}}{{.Module.Path}}\t{{.Module.Version}}\t{{.Module.Dir}}{{end}}')) {
    const [name, version, dir] = line.split('\t')
    found.push([`${name} ${version}`, licenseFiles(dir, name)])
  }
  return found
}

function npmComponent(name) {
  const dir = join(web, 'node_modules', name)
  const { version, license } = JSON.parse(read(dir, 'package.json'))
  let files
  if (name === 'vite') {
    // The rest of its file covers the build tool's own dependencies, which do not ship.
    const [core, rest] = read(dir, 'LICENSE.md').split('# Licenses of bundled dependencies')
    if (rest === undefined) throw new Error('vite/LICENSE.md changed its layout')
    files = [['LICENSE.md (Vite core license)', core.trimEnd()]]
  } else {
    files = licenseFiles(dir, name)
    if (name === 'rolldown') {
      // Its runtime helpers, which end up in the bundle, come from esbuild.
      const esbuild = read(dir, 'THIRD-PARTY-LICENSE').split('\n---\n').find((part) => part.includes('Evan Wallace'))
      if (!esbuild) throw new Error('rolldown no longer lists esbuild')
      files = files.filter(([f]) => f === 'LICENSE').concat([['THIRD-PARTY-LICENSE (esbuild)', esbuild.trim()]])
    }
  }
  return [`${name} ${version} (${license})`, files]
}

async function webComponents() {
  const { output } = await build({ root: web, logLevel: 'error', build: { write: false } })
  const names = new Set()
  for (const file of output) {
    if (file.type === 'asset') {
      if (String(file.source).startsWith('/*! tailwindcss ')) names.add('tailwindcss')
      continue
    }
    for (const [id, module] of Object.entries(file.modules)) {
      if (!module.renderedLength) continue
      const inPackage = id.match(/.*\/node_modules\/((?:@[^/]+\/)?[^/]+)\//)
      if (inPackage) names.add(inPackage[1])
      else if (id.startsWith('\0vite/')) names.add('vite')
      else if (id.startsWith('\0rolldown/')) names.add('rolldown')
      else if (id.startsWith('\0')) throw new Error(`unknown bundled module ${JSON.stringify(id)}`)
    }
  }
  return [...names].sort().map(npmComponent)
}

// Art copied into the app, which neither build graph names.
const assetComponents = () => [
  ['Kenney Input Prompts 1.5, controller button glyphs (CC0 1.0 Public Domain)', [['LICENSE.txt', read(web, 'src/assets/glyphs/LICENSE.txt')]]],
]

function section([title, files]) {
  const body = files.map(([file, text]) => `--- ${file} ---\n\n${text}`).join('\n\n')
  if (body.split('\n').includes(RULE)) throw new Error(`${title}: a license text holds the section rule`)
  return `${RULE}\n${title}\n${RULE}\n\n${body}\n`
}

if (!existsSync(join(root, 'LICENSE'))) throw new Error('run from the repository')
const components = [...goComponents(), ...(await webComponents()), ...assetComponents()]
const header = `THIRD-PARTY NOTICES

Serverus is an independent project by JuJoAr Labs, released under the MIT
License below. It is not affiliated with or endorsed by Clone Hero, YARG, YARC,
enchor.us or RhythmVerse.

The sections after it hold the license texts of the ${components.length} third-party components
that ship inside Serverus.exe.
`
const sections = [['Serverus (MIT)', [['LICENSE', read(root, 'LICENSE')]]], ...components]
writeFileSync(join(root, 'THIRD_PARTY_NOTICES.txt'), `${header}\n${sections.map(section).join('\n')}`)
console.log(`THIRD_PARTY_NOTICES.txt: ${components.length} third-party components`)
for (const [title, files] of components) console.log(`  ${title} [${files.map(([f]) => f).join(', ')}]`)
