const fs = require('fs')

const now = new Date()
const packDate = `${now.getUTCFullYear()}${String(now.getUTCMonth() + 1).padStart(2, '0')}${String(now.getUTCDate()).padStart(2, '0')}`

const envFilePath = '.env'
let envContent = fs.readFileSync(envFilePath, 'utf-8')
// Collapse blank lines accumulated by the old script, then set the version.
envContent = envContent.replace(/\n{3,}/g, '\n\n')
const versionRegex = /^VITE_APP_VERSION=.*$/m
if (versionRegex.test(envContent))
  envContent = envContent.replace(versionRegex, `VITE_APP_VERSION=${packDate}`)
else
  envContent = `${envContent.replace(/\n*$/, '\n')}VITE_APP_VERSION=${packDate}\n`

fs.writeFileSync(envFilePath, envContent)
console.log('update to .env file.', packDate)
