import fs from 'node:fs'
import os from 'node:os'
import path from 'node:path'
import { fileURLToPath } from 'node:url'
import ci from 'miniprogram-ci'

const __dirname = path.dirname(fileURLToPath(import.meta.url))
const frontendDir = path.resolve(__dirname, '..')
const projectPath = path.join(frontendDir, 'dist', 'build', 'mp-weixin')
const appid = process.env.WX_APP_ID || 'wxcfe982f21211f9c6'

function readVersion() {
  if (process.env.MP_VERSION) return process.env.MP_VERSION
  try {
    const src = fs.readFileSync(path.join(frontendDir, 'src', 'utils', 'changelog.js'), 'utf8')
    const match = src.match(/CURRENT_VERSION\s*=\s*['"]([^'"]+)['"]/)
    if (match) return match[1]
  } catch {}
  return '2.0.0'
}

function findPrivateKeyPath() {
  const candidates = [
    process.env.MP_PRIVATE_KEY_PATH,
    path.join(os.homedir(), 'Downloads', `private.${appid}.key`),
    path.join(frontendDir, `private.${appid}.key`),
    path.resolve(frontendDir, '..', '..', `private.${appid}.key`)
  ].filter(Boolean)

  for (const p of candidates) {
    if (fs.existsSync(p)) return p
  }
  return null
}

async function main() {
  if (!fs.existsSync(path.join(projectPath, 'app.json'))) {
    console.error('未找到编译产物 dist/build/mp-weixin，请先执行 npm run build:mp-weixin')
    process.exit(1)
  }

  const privateKeyPath = findPrivateKeyPath()
  if (!privateKeyPath) {
    console.error(`未找到微信小程序上传私钥文件 private.${appid}.key`)
    console.error(`请从微信公众平台「开发管理 → 开发设置 → 小程序代码上传」下载私钥到 ~/Downloads/private.${appid}.key，或通过 MP_PRIVATE_KEY_PATH 指定路径。`)
    process.exit(1)
  }

  const version = readVersion()
  const desc = process.env.MP_DESC || `v${version} Apple HIG 风格重构、训练 PR/计时器与云端饮食规划`

  console.log(`正在上传微信小程序 (${appid}) v${version} ...`)
  const project = new ci.Project({
    appid,
    type: 'miniProgram',
    projectPath,
    privateKeyPath,
    ignores: ['node_modules/**/*']
  })

  const uploadResult = await ci.upload({
    project,
    version,
    desc,
    setting: {
      es6: true,
      es7: true,
      minify: true,
      autoPrefixWXSS: true
    },
    onProgressUpdate: (info) => {
      if (info && info._msg) {
        console.log(`  [${info._status || 'info'}] ${info._msg}`)
      }
    }
  })

  console.log('上传成功！请前往微信公众平台「管理 → 版本管理」设为体验版或提交审核。')
  console.log(JSON.stringify(uploadResult, null, 2))
}

main().catch((err) => {
  console.error('上传失败:', err?.message || err)
  process.exit(1)
})
