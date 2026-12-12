import { defineConfig, loadEnv } from 'vite'
import vue from '@vitejs/plugin-vue'
import path from 'path'
import { designPreview } from './dev/design-preview.ts'

export default ({ mode }: { mode: string }) => {
    const env = loadEnv(mode, process.cwd(), '')
    const appVersion = `${Date.now()}`

    return defineConfig({
        plugins: [
            vue(),
            {
                name: 'android-bundle',
                apply: (_, config) => config.mode === 'android',
                transformIndexHtml(html) {
                    // Android uses the system font and Telegram OAuth.
                    return html.replace(/<!-- web-only -->[\s\S]*?<!-- \/web-only -->/, '')
                },
                generateBundle(_, bundle) {
                    for (const chunk of Object.values(bundle)) {
                        if (chunk.type !== 'chunk') continue
                        for (const id of chunk.moduleIds) {
                            if (/\/src\/(api\/admin\.ts|views\/AdminPage\.vue)$/.test(id)) {
                                this.error(`Unexpected admin module in Android build: ${id}`)
                            }
                        }
                    }
                },
            },
            ...(env.TERMORIZE_DESIGN_PREVIEW === '1' ? [designPreview()] : []),
            {
                name: 'app-version',
                transformIndexHtml(html) {
                    return html.replace('<head>', `<head>\n    <meta name="app-version" content="${appVersion}">`)
                },
            },
        ],
        define: {
            __APP_VERSION__: JSON.stringify(appVersion),
        },
        build: {
            target: ['chrome107', 'edge107', 'firefox104', 'safari16'],
        },
        resolve: {
            alias: {
                '@': path.resolve(import.meta.dirname, './src'),
            },
        },
        server: {
            host: env.HOST,
            port: +(env.PORT || 8080),
        },
    })
}
