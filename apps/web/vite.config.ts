import tailwindcss from '@tailwindcss/vite';
import adapter from '@sveltejs/adapter-cloudflare';
import { sveltekit } from '@sveltejs/kit/vite';
import { defineConfig } from 'vite';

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
		'frame-src': [GSI],
		'font-src': ['self', 'data:'],
		'object-src': ['none'],
		'base-uri': ['self'],
		'form-action': ['self'],
		'frame-ancestors': ['none'],
		...(dev ? {} : { 'upgrade-insecure-requests': true })
	};
	return { mode: 'auto' as const, directives };
}

export default defineConfig(({ command }) => ({
	plugins: [
		tailwindcss(),
		sveltekit({
			compilerOptions: {
				// Force runes mode for the project, except for libraries. Can be removed in svelte 6.
				runes: ({ filename }) =>
					filename.split(/[/\\]/).includes('node_modules') ? undefined : true
			},
			adapter: adapter(),
			csp: contentSecurityPolicy(command === 'serve'),
			inlineStyleThreshold: 8192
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
