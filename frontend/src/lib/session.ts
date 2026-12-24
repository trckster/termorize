// Serialize cookie changes across tabs so a renewal cannot undo a logout or a new login.
async function changeSession<T>(run: () => Promise<T>, unavailable: () => Promise<T>): Promise<T> {
    let started = false
    try {
        if (navigator.locks) {
            return await navigator.locks.request('termorize-session', () => {
                started = true
                return run()
            })
        }
    } catch (error) {
        // Storage restrictions can deny lock acquisition. Never replay a request that already ran.
        if (started) throw error
    }
    return unavailable()
}

export function createSessionClient(apiUrl: string) {
    // Framed Mini App tokens stay in memory for the lifetime of the document.
    let accessToken: string | undefined
    let pending: Promise<void> | undefined

    async function renew(token?: string) {
        const response = await fetch(apiUrl + '/session/renew', {
            method: 'POST',
            credentials: token ? 'omit' : 'include',
            headers: token ? { Authorization: 'Bearer ' + token } : {},
            signal: AbortSignal.timeout(10000),
        })
        if (token && response.status === 200) {
            const body = await response.json()
            if (accessToken === token && body.access_token) accessToken = body.access_token
        }
    }

    async function request(path: string, options: RequestInit): Promise<Response> {
        const token = accessToken
        const headers = new Headers(options.headers)
        if (token) headers.set('Authorization', 'Bearer ' + token)

        const send = () => fetch(apiUrl + path, { credentials: 'include', ...options, headers })
        if (['/logout', '/telegram/login/callback', '/guest/login'].includes(path)) return changeSession(send, send)

        const response = await send()
        if (response.headers.get('X-Renew-Session') === '1' && token === accessToken && !pending) {
            pending = (token ? renew(token) : changeSession(() => renew(), async () => {}))
                .catch(() => {
                    // Retry on the next authenticated request without failing the original action.
                })
                .finally(() => {
                    pending = undefined
                })
        }
        return response
    }

    return {
        request,
        setToken(token?: string) {
            accessToken = token
        },
        hasToken: () => Boolean(accessToken),
    }
}
