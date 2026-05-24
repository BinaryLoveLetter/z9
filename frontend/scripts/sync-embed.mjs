import { cp, mkdir, rm, writeFile } from 'node:fs/promises'
import { dirname, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'

const scriptDir = dirname(fileURLToPath(import.meta.url))
const frontendDir = resolve(scriptDir, '..')
const rootDir = resolve(frontendDir, '..')
const sourceDir = resolve(frontendDir, 'dist')
const targetDir = resolve(rootDir, 'internal', 'app', 'dist')

await rm(targetDir, { recursive: true, force: true })
await mkdir(dirname(targetDir), { recursive: true })
await cp(sourceDir, targetDir, { recursive: true })
await writeFile(resolve(targetDir, '.gitkeep'), '')

console.log(`synced ${sourceDir} -> ${targetDir}`)
