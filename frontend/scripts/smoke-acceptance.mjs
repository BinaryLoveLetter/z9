import { spawn } from 'node:child_process'
import { dirname, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'

const SCRIPT_DIR = dirname(fileURLToPath(import.meta.url))
const FRONTEND_DIR = resolve(SCRIPT_DIR, '..')

const checks = [
  ['smoke:workspace-save', 'workspace save conflict reload'],
  ['smoke:session-restore', 'session restore source guard'],
  ['smoke:permission-flow', 'permission prompt flow'],
  ['smoke:failure-recovery', 'failure recovery flow'],
  ['smoke:ui', 'baseline browser UI'],
  ['smoke:session-restore:ui', 'session restore browser UI'],
]

async function main() {
  const started = Date.now()
  for (const [script, label] of checks) {
    await runNpmScript(script, label)
  }
  const seconds = ((Date.now() - started) / 1000).toFixed(1)
  console.log(`smoke:acceptance:ok ${checks.length} checks in ${seconds}s`)
}

function runNpmScript(script, label) {
  console.log(`[acceptance] ${label}: npm run ${script}`)
  return new Promise((resolve, reject) => {
    const npmExecPath = process.env.npm_execpath
    if (!npmExecPath) {
      reject(new Error('npm_execpath is unavailable'))
      return
    }
    const child = spawn(process.execPath, [npmExecPath, 'run', script], {
      cwd: FRONTEND_DIR,
      stdio: 'inherit',
    })
    child.on('error', reject)
    child.on('exit', (code) => {
      if (code === 0) {
        resolve()
        return
      }
      reject(new Error(`${script} failed with exit code ${code}`))
    })
  })
}

main().catch((error) => {
  console.error(error instanceof Error ? error.message : String(error))
  process.exit(1)
})
