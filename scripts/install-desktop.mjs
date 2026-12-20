import { chmodSync, copyFileSync, cpSync, mkdirSync, readFileSync, writeFileSync } from 'node:fs'
import { homedir } from 'node:os'
import { spawnSync } from 'node:child_process'
import { fileURLToPath } from 'node:url'
import { parseArgs } from 'node:util'
import path from 'node:path'

if (process.platform !== 'linux') throw new Error('This installer is for Linux only.')
const { values } = parseArgs({ options: { prefix: { type: 'string' } } })
const root = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..')
const prefix = path.resolve(values.prefix || path.join(homedir(), '.local'))
const data = path.resolve(values.prefix ? path.join(prefix, 'share') : process.env.XDG_DATA_HOME || path.join(prefix, 'share'))
const appID = 'io.localsender.LocalSender'
const executable = path.join(prefix, 'bin', 'local-sender')
if (/[=\r\n]/.test(executable)) throw new Error('The install path must not contain = or line breaks.')
mkdirSync(path.dirname(executable), { recursive: true })
copyFileSync(path.join(root, 'bin', 'local-sender'), executable)
chmodSync(executable, 0o755)
cpSync(path.join(root, 'bin', 'share', 'icons', 'hicolor'), path.join(data, 'icons', 'hicolor'), { recursive: true })
const applications = path.join(data, 'applications')
mkdirSync(applications, { recursive: true })
// Exec quoting follows https://specifications.freedesktop.org/desktop-entry/latest/exec-variables.html.
// GLib resolves the executable before expanding %%: use env as the executable
// so installation paths containing a literal percent remain launchable.
const exec = '"' + executable.replace(/(["`$\\])/g, '\\$1').replaceAll('\\', '\\\\').replaceAll('%', '%%') + '"'
const template = readFileSync(path.join(root, 'bin', 'share', 'applications', `${appID}.desktop`), 'utf8')
writeFileSync(path.join(applications, `${appID}.desktop`), template.replace('Exec=local-sender\n', `Exec=/usr/bin/env -- ${exec}\n`).replace('TryExec=local-sender\n', ''))
for (const [command, args] of [
  ['update-desktop-database', [applications]],
  ['gtk-update-icon-cache', ['--force', '--ignore-theme-index', path.join(data, 'icons', 'hicolor')]],
]) {
  const result = spawnSync(command, args, { stdio: 'inherit' })
  if (result.error && result.error.code !== 'ENOENT') throw result.error
  if (result.status && result.status !== 0) console.warn(`${command} exited with ${result.status}; files were installed.`)
}
console.log(`Installed Local Sender: ${executable}`)
console.log(`Desktop entry: ${path.join(applications, `${appID}.desktop`)}`)
