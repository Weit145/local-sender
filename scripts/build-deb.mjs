import { chmodSync, copyFileSync, cpSync, mkdirSync, mkdtempSync, readFileSync, rmSync, writeFileSync } from 'node:fs'
import { spawnSync } from 'node:child_process'
import { fileURLToPath } from 'node:url'
import os from 'node:os'
import path from 'node:path'

const platform = process.env.GOOS || ({ win32: 'windows', darwin: 'darwin', linux: 'linux' }[process.platform])
if (platform !== 'linux') throw new Error('Debian packages can only be built for Linux.')
const arch = process.env.GOARCH || ({ x64: 'amd64', arm64: 'arm64' }[process.arch])
if (!arch) throw new Error('Unsupported CPU architecture.')

const root = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..')
const appID = 'io.localsender.LocalSender'
const { version } = JSON.parse(readFileSync(path.join(root, 'frontend', 'package.json'), 'utf8'))
if (!version) throw new Error('Could not read application version from frontend/package.json.')

const bin = path.join(root, 'bin')
const staging = mkdtempSync(path.join(os.tmpdir(), 'localsender-deb-'))
chmodSync(staging, 0o755)
const output = path.join(bin, `local-sender_${version}_${arch}.deb`)

try {
  mkdirSync(path.join(staging, 'DEBIAN'), { recursive: true })
  writeFileSync(
    path.join(staging, 'DEBIAN', 'control'),
    `Package: local-sender
Version: ${version}
Architecture: ${arch}
Section: net
Priority: optional
Maintainer: Weit145
Depends: libgtk-4-1, libwebkitgtk-6.0-1
Description: Local Sender — устройства рядом, сообщения напрямую.
 Сообщения напрямую между устройствами в локальной сети.
`,
  )
  const usrBin = path.join(staging, 'usr', 'bin')
  mkdirSync(usrBin, { recursive: true })
  const executable = path.join(usrBin, 'local-sender')
  copyFileSync(path.join(bin, 'local-sender'), executable)
  chmodSync(executable, 0o755)
  const applications = path.join(staging, 'usr', 'share', 'applications')
  mkdirSync(applications, { recursive: true })
  copyFileSync(
    path.join(bin, 'share', 'applications', `${appID}.desktop`),
    path.join(applications, `${appID}.desktop`),
  )
  cpSync(
    path.join(bin, 'share', 'icons', 'hicolor'),
    path.join(staging, 'usr', 'share', 'icons', 'hicolor'),
    { recursive: true },
  )
  mkdirSync(bin, { recursive: true })
  const result = spawnSync(
    'dpkg-deb',
    ['--build', '--root-owner-group', staging, output],
    { stdio: 'inherit' },
  )
  if (result.error) throw result.error
  if (result.status !== 0) process.exit(result.status ?? 1)
  console.log(`Built package: ${output}`)
} finally {
  rmSync(staging, { recursive: true, force: true })
}
