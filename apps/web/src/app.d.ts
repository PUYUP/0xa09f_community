// See https://svelte.dev/docs/kit/types#app.d.ts
declare global {
	namespace App {
		interface Locals {
			/** Valid (or freshly refreshed) access token for calls to the Go API. */
			accessToken?: string;
			/** From the a09f_theme cookie; "system" follows the device. */
			theme: import('#lib/theme.js').Theme;
			/** From the a09f_field cookie: what is shown of everyone's work; '' both fields. */
			field: import('#lib/fields.js').WorkField | '';
		}
		// interface Error {}
		// interface PageData {}
		// interface PageState {}
		// interface Platform {}
	}
}

export {};
