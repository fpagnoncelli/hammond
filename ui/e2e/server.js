// Builds Hammond and runs it with an empty database and the UI in ./dist.
import { execFileSync, spawn } from 'node:child_process'
import { mkdtempSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { join } from 'node:path'
import { fileURLToPath } from 'node:url'
import { startProvider } from './oidc-provider.js'

const issuer = 'http://localhost:3101'
startProvider(issuer)

const data = mkdtempSync(join(tmpdir(), 'hammond-e2e-'))
const binary = join(data, process.platform === 'win32' ? 'hammond.exe' : 'hammond')
execFileSync('go', ['build', '-o', binary, '.'], {
  cwd: fileURLToPath(new URL('../../server', import.meta.url)),
  stdio: 'inherit',
})

const server = spawn(binary, {
  cwd: fileURLToPath(new URL('..', import.meta.url)),
  stdio: 'inherit',
  env: {
    ...process.env,
    PORT: '3100',
    CONFIG: data,
    DATA: data,
    GIN_MODE: 'release',
    DISABLE_BACKUPS: 'true',
    OIDC_ISSUER: issuer,
    OIDC_CLIENT_ID: 'hammond',
    OIDC_CLIENT_SECRET: 'secret',
    OIDC_PROVIDER_NAME: 'Test SSO',
    OIDC_AUTO_REGISTER: 'true',
  },
})
server.on('exit', (code) => process.exit(code ?? 1))
