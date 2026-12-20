import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { fileURLToPath } from 'node:url'
import path from 'node:path'

const root = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..')
const source = path.join(root, 'internal', 'appicon')
const appID = 'io.localsender.LocalSender'

export function checkDesktopIcons(platform, bin) {
  assert.deepEqual(readFileSync(path.join(root, 'frontend', 'public', 'app-icon.svg')), readFileSync(path.join(source, 'icon.svg')))
  const ico = readFileSync(path.join(source, 'icon.ico'))
  assert.equal(ico.readUInt16LE(2), 1, 'Invalid ICO type')
  assert.equal(ico.readUInt16LE(4), 6, 'ICO must include six sizes')
  const icns = readFileSync(path.join(source, 'icon.icns'))
  assert.equal(icns.toString('ascii', 0, 4), 'icns')
  assert.equal(icns.readUInt32BE(4), icns.length, 'Truncated ICNS')
  for (const [arch, machine] of [['amd64', 0x8664], ['arm64', 0xaa64]]) {
    const resource = readFileSync(path.join(root, 'cmd', 'desktop', `icon_windows_${arch}.syso`))
    assert.equal(resource.readUInt16LE(0), machine, `Wrong resource architecture: ${arch}`)
    assert.equal(resource.toString('ascii', 20, 25), '.rsrc')
  }
  for (const size of [16, 24, 32, 48, 64, 128, 256, 512, 1024]) {
    const png = readFileSync(path.join(source, `icon-${size}.png`))
    assert.equal(png.toString('hex', 0, 8), '89504e470d0a1a0a')
    assert.equal(png.readUInt32BE(16), size)
    assert.equal(png.readUInt32BE(20), size)
    assert.equal(png[25], 6, 'PNG must retain its alpha channel')
    if (platform === 'linux') assert.deepEqual(readFileSync(path.join(bin, 'share', 'icons', 'hicolor', `${size}x${size}`, 'apps', `${appID}.png`)), png)
  }
  if (platform === 'linux') {
    const entry = readFileSync(path.join(bin, 'share', 'applications', `${appID}.desktop`), 'utf8')
    assert(entry.includes(`Icon=${appID}\n`))
    assert(entry.includes(`StartupWMClass=${appID}\n`))
    assert.deepEqual(readFileSync(path.join(bin, 'share', 'icons', 'hicolor', 'scalable', 'apps', `${appID}.svg`)), readFileSync(path.join(source, 'icon.svg')))
  }
  if (platform === 'darwin') {
    const contents = path.join(bin, 'Local Sender.app', 'Contents')
    assert(readFileSync(path.join(contents, 'Info.plist'), 'utf8').includes('<key>CFBundleIconFile</key><string>local-sender.icns</string>'))
    assert.deepEqual(readFileSync(path.join(contents, 'Resources', 'local-sender.icns')), icns)
  }
  if (platform === 'windows') checkWindowsExecutable(path.join(bin, 'local-sender.exe'))
  console.log(`Verified ${platform} desktop icons.`)
}

function checkWindowsExecutable(filename) {
  const exe = readFileSync(filename)
  const pe = exe.readUInt32LE(0x3c)
  assert.equal(exe.toString('ascii', pe, pe+4), 'PE\0\0')
  const optional = pe+24
  const directories = optional + (exe.readUInt16LE(optional) === 0x20b ? 112 : 96)
  const resourceRVA = exe.readUInt32LE(directories+16)
  assert(resourceRVA, 'Executable has no Windows resources')
  const sections = optional+exe.readUInt16LE(pe+20)
  for (let i=0; i<exe.readUInt16LE(pe+6); i++) {
    const section = sections+i*40
    const rva = exe.readUInt32LE(section+12)
    const length = Math.max(exe.readUInt32LE(section+8), exe.readUInt32LE(section+16))
    if (resourceRVA < rva || resourceRVA >= rva+length) continue
    const directory = exe.readUInt32LE(section+20)+resourceRVA-rva
    const types = new Set()
    const count = exe.readUInt16LE(directory+12)+exe.readUInt16LE(directory+14)
    for (let j=0; j<count; j++) types.add(exe.readUInt32LE(directory+16+j*8))
    for (const type of [3,14,24]) assert(types.has(type), `Missing Windows resource type ${type}`)
    return
  }
  throw new Error('Windows resource directory could not be located')
}
