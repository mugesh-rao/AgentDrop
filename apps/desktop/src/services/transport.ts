import { Code, ConnectError, type Interceptor, type Transport } from '@connectrpc/connect'
import { createConnectTransport } from '@connectrpc/connect-web'

function sleep(ms: number): Promise<void> {
  return new Promise((resolve) => setTimeout(resolve, ms))
}

export function createDaemonTransport(baseUrl: string, token: string): Transport {
  const authInterceptor: Interceptor = (next) => async (req) => {
    req.header.set('Authorization', `Bearer ${token}`)
    let attempt = 0
    for (;;) {
      try {
        return await next(req)
      } catch (err) {
        if (err instanceof ConnectError && err.code === Code.Unavailable && attempt < 3) {
          attempt += 1
          const jitter = Math.floor(Math.random() * 120)
          await sleep(150 * attempt + jitter)
          continue
        }
        throw err
      }
    }
  }

  return createConnectTransport({
    baseUrl,
    useBinaryFormat: import.meta.env.PROD,
    interceptors: [authInterceptor],
  })
}
