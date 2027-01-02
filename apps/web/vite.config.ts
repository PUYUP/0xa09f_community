import tailwindcss from '@tailwindcss/vite';
import adapter from '@sveltejs/adapter-cloudflare';
import { sveltekit } from '@sveltejs/kit/vite';
import { defineConfig, type Plugin } from 'vite';
import fs from 'node:fs';
import path from 'node:path';

// Content Security Policy. SvelteKit adds a nonce for the scripts it renders,
// so nothing else may run: no injected <script>, no inline handlers.
//  - Google Sign-In: its script, iframe and API live under accounts.google.com/gsi/.
//  - Images: logos come from the media bucket's public URL (any HTTPS host).
//  - Uploads: the browser PUTs files to the object store with presigned URLs
//    (Cloudflare R2 in production, the local SeaweedFS in development).
//  - Styles: 'unsafe-inline' because Svelte and the UI library set style
//    attributes; scripts, the real XSS risk, stay locked down.
type KitOptions = NonNullable<Parameters<typeof sveltekit>[0]>;
type CspDirectives = NonNullable<NonNullable<KitOptions['csp']>['directives']>;

const GSI = 'https://accounts.google.com/gsi/' as const;
function contentSecurityPolicy(dev: boolean) {
	const devStorage: CspDirectives['img-src'] = dev ? ['http://localhost:8333'] : [];
	const directives: CspDirectives = {
		'default-src': ['self'],
		'script-src': ['self', `${GSI}client`],
		'style-src': ['self', 'unsafe-inline', `${GSI}style`],
		'img-src': ['self', 'data:', 'blob:', 'https:', ...devStorage],
		'connect-src': ['self', GSI, 'https://*.r2.cloudflarestorage.com', ...devStorage],
		'frame-src': [GSI, 'https://www.youtube-nocookie.com'],
		'font-src': ['self', 'data:'],
		'object-src': ['none'],
		'base-uri': ['self'],
		'form-action': ['self'],
		'frame-ancestors': ['none'],
		...(dev ? {} : { 'upgrade-insecure-requests': true })
	};
	return { mode: 'auto' as const, directives };
}

/**
 * The drawing editor's fonts (Excalidraw), served from this site: the CSP
 * allows fonts from here only, and no third party learns who draws. Copied
 * from the package to static/excalidraw/fonts (not in git) before dev and
 * build; window.EXCALIDRAW_ASSET_PATH points there (lib/drawing).
 */
function excalidrawFonts(): Plugin {
	return {
		name: 'a09f-excalidraw-fonts',
		buildStart() {
			const from = path.resolve('node_modules/@excalidraw/excalidraw/dist/prod/fonts');
			const to = path.resolve('static/excalidraw/fonts');
			if (fs.existsSync(from) && !fs.existsSync(path.join(to, 'Excalifont'))) fs.cpSync(from, to, { recursive: true });
		}
	};
}

export default defineConfig(({ command }) => ({
	plugins: [
		excalidrawFonts(),
		tailwindcss(),
		sveltekit({
			compilerOptions: {
				// Force runes mode for the project, except for libraries. Can be removed in svelte 6.
				runes: ({ filename }) =>
					filename.split(/[/\\]/).includes('node_modules') ? undefined : true
			},
			adapter: adapter(),
			csp: contentSecurityPolicy(command === 'serve'),
			inlineStyleThreshold: 8192,
			// Registered by the layout, for who is logged in (src/service-worker).
			serviceWorker: { register: false }
		})
	],
	ssr: {
		optimizeDeps: {
			// In dev, Vite pre-bundled @sveltejs/kit into a second copy for SSR, so
			// `redirect()`/`fail()` from our server code were not recognised by the
			// SvelteKit runtime (a redirect surfaced as a 500 "[object Object]").
			exclude: ['@sveltejs/kit'],
			// Pre-bundle UI deps at startup; discovered mid-request they trigger a
			// reload that fails the first page view after `npm run dev`.
			include: ['bits-ui', 'tailwind-variants', 'clsx', 'tailwind-merge']
		}
	}
}));
