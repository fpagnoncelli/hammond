// A minimal OpenID Connect provider that logs everybody in as the same user.
import { createHash, generateKeyPairSync, randomUUID, sign } from 'node:crypto'
import { createServer } from 'node:http'

const user = { sub: 'olga', name: 'Olga', email: 'olga@example.test', email_verified: true }

export function startProvider(issuer) {
  const { publicKey, privateKey } = generateKeyPairSync('rsa', { modulusLength: 2048 })
  const logins = new Map()

  const encode = (value) => Buffer.from(JSON.stringify(value)).toString('base64url')
  const jwt = (claims) => {
    const content = `${encode({ alg: 'RS256', kid: 'key' })}.${encode(claims)}`
    return `${content}.${sign('sha256', Buffer.from(content), privateKey).toString('base64url')}`
  }

  createServer(async (request, response) => {
    const { pathname, searchParams } = new URL(request.url, issuer)
    const json = (body, status = 200) => {
      response.writeHead(status, { 'Content-Type': 'application/json' }).end(JSON.stringify(body))
    }
    if (pathname === '/.well-known/openid-configuration') {
      json({
        issuer,
        authorization_endpoint: `${issuer}/authorize`,
        token_endpoint: `${issuer}/token`,
        jwks_uri: `${issuer}/keys`,
        response_types_supported: ['code'],
        subject_types_supported: ['public'],
        id_token_signing_alg_values_supported: ['RS256'],
      })
    } else if (pathname === '/keys') {
      json({ keys: [{ ...publicKey.export({ format: 'jwk' }), kid: 'key', alg: 'RS256', use: 'sig' }] })
    } else if (pathname === '/authorize') {
      const code = randomUUID()
      logins.set(code, searchParams)
      const back = new URL(searchParams.get('redirect_uri'))
      back.search = new URLSearchParams({ code, state: searchParams.get('state') })
      response.writeHead(302, { Location: back.href }).end()
    } else if (pathname === '/token') {
      let body = ''
      for await (const chunk of request) body += chunk
      const form = new URLSearchParams(body)
      const login = logins.get(form.get('code'))
      logins.delete(form.get('code'))
      const challenge = createHash('sha256')
        .update(form.get('code_verifier') || '')
        .digest('base64url')
      if (login?.get('code_challenge') !== challenge) return json({ error: 'invalid_grant' }, 400)
      const now = Math.floor(Date.now() / 1000)
      const claims = {
        ...user,
        iss: issuer,
        aud: login.get('client_id'),
        nonce: login.get('nonce'),
        iat: now,
        exp: now + 300,
      }
      json({ access_token: randomUUID(), token_type: 'Bearer', expires_in: 300, id_token: jwt(claims) })
    } else {
      json({ error: 'not_found' }, 404)
    }
  }).listen(new URL(issuer).port)
}
