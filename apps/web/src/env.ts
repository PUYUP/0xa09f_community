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
	GOOGLE_CLIENT_ID: {
		public: true,
		schema: (value) => value ?? '',
		description: 'Google Identity Services web client ID. Empty hides the Google button.'
	}
});
