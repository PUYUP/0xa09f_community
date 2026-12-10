import tailwindcss from '@tailwindcss/vite';
import adapter from '@sveltejs/adapter-cloudflare';
import { sveltekit } from '@sveltejs/kit/vite';
import { defineConfig } from 'vite';

export default defineConfig({
	plugins: [
		tailwindcss(),
		sveltekit({
			compilerOptions: {
				// Force runes mode for the project, except for libraries. Can be removed in svelte 6.
				runes: ({ filename }) =>
					filename.split(/[/\\]/).includes('node_modules') ? undefined : true
			},
			adapter: adapter()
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
});
