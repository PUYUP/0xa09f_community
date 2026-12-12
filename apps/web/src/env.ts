import { defineEnvVars } from '@sveltejs/kit/env';

function baseUrl(value: string | undefined) {
	if (!value) throw new Error('required');
	new URL(value); // throws on malformed URLs
	return value.replace(/\/+$/, '');
}

export const variables = defineEnvVars({
	AUTH_URL: {
		schema: baseUrl,
		description: 'Django auth service (allauth headless). Dev: http://127.0.0.1:8180'
	},
	API_URL: {
		schema: baseUrl,
		description: 'Go API. Dev: http://127.0.0.1:8080'
	},
	INTERNAL_SECRET: {
		description: 'Shared secret sent to the auth service as X-A09f-Internal'
	},
	SITE_URL: {
		public: true,
		schema: (value) => (value ? baseUrl(value) : ''),
		description:
			'Public address of the site, for canonical links, Open Graph and the sitemap (e.g. https://a09f.com). Empty: the address the request came in on.'
	},
	GOOGLE_CLIENT_ID: {
		public: true,
		schema: (value) => value ?? '',
		description: 'Google Identity Services web client ID. Empty hides the Google button.'
	},
	GOOGLE_CLIENT_SECRET: {
		schema: (value) => value ?? '',
		description:
			"The same OAuth client's secret. Set: the Google button uses the code flow (the server trades the code for an ID token). Empty: Google's own button does the work under ours."
	}
});
