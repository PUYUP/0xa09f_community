<!-- Explains the red asterisk on required fields; once, at the top of a form
     that mixes required and optional fields. -->
<script lang="ts">
	let { class: className = '' }: { class?: string } = $props();
</script>

<p class="text-muted-foreground text-sm {className}">Fields marked <span class="text-destructive font-semibold" aria-hidden="true">*</span><span class="sr-only">with an asterisk</span> are required.</p>
