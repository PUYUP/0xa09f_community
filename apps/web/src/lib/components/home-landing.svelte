<!--
  The home page for visitors (signed out): what a09f is for and what it
  does, shown with the product itself (a logbook entry with a photo marked
  up in the drawing editor, a circuit sketched with its symbols) rather than
  told. The live part of the site (who needs help, the feed) comes in as
  children, between the features and the questions.

  The pictures in /landing are drawings from the demo workshop (DEMO): a
  public-domain photo with notes added, and sketches drawn for it.
-->
<script module lang="ts">
	/** The public demo workshop: real-looking repairs and projects to look around in. */
	export const DEMO = '0xbit';

	/** The questions people ask before joining; also the page's FAQ schema. */
	export const FAQ: { q: string; a: string }[] = [
		{
			q: 'Is a09f free?',
			a: 'Yes. Joining is free, and so are workshops, logbooks, photos and drawings.'
		},
		{
			q: 'Who can see my workshop?',
			a: 'You choose for each workshop: public (anyone, also search engines), a09f members (anyone signed in) or private (only its members). A device owner’s name and contact details are only ever seen by the workshop’s own people.'
		},
		{
			q: 'Does it work on my phone at the bench?',
			a: 'Yes. a09f runs in the browser on phones, tablets and computers: take a photo, mark it up with your finger or a pen, and it is in the logbook.'
		},
		{
			q: 'Do I have to choose the device before writing anything down?',
			a: 'No. Start a quick log from the + button, write and draw straight away, and assign it to a repair or project later. Until then it waits under Unfinished in your workshop.'
		},
		{
			q: 'What goes into a logbook entry?',
			a: 'Text with a status (received, diagnosing, in repair, testing, done), photos and drawings, measurements and code as code blocks, attachments such as PDFs and logs, and the tools and parts used, which come off your stock.'
		}
	];
</script>

<script lang="ts">
	import type { Snippet } from 'svelte';
	import * as Icon from '#lib/icons.js';
	import { Button } from '#lib/components/ui/button/index.js';

	let { children }: { children?: Snippet } = $props();

	const demo = `/w/${DEMO}`;

	// A repair's logbook, as the demo workshop has it (the Grundig radio).
	const timeline = [
		{ date: 'Jan 14', status: 'Received', text: 'Unpacked and photographed. Hum on all bands, FM weak.' },
		{ date: 'Jan 15', status: 'Diagnosing', text: 'Main supply rail measures 310 V, should be about 280 V.', sketch: true },
		{ date: 'Jan 22', status: 'In repair', text: 'Replaced the rectifier and two coupling capacitors.' },
		{ date: 'Jan 24', status: 'Done', text: 'Checked the bias after an hour warm. Back on the shelf.' }
	];
</script>

{#snippet check(text: string)}
	<li class="flex gap-2.5"><Icon.Accept class="text-primary mt-1 size-5 shrink-0" aria-hidden="true" /><span>{text}</span></li>
{/snippet}

<!-- 1. What it is, and a logbook entry to show it. -->
<section class="grid items-center gap-8 py-6 sm:py-10 lg:grid-cols-[1fr_1.1fr] lg:gap-12">
	<div class="space-y-5">
		<p class="text-primary text-lg font-semibold sm:text-xl">Collect the devices you love.</p>
		<h1 class="text-4xl leading-tight font-bold tracking-tight sm:text-5xl">
			Log every repair.<br />Share every teardown.
		</h1>
		<p class="text-muted-foreground max-w-xl text-lg sm:text-xl">
			A logbook for every device on your bench: measurements, photos you can draw on, circuit sketches, parts and status.
			Keep it for yourself, run it with friends, or ask the community when you are stuck.
		</p>
		<div class="flex flex-wrap gap-3">
			<Button href="/signup" size="lg" class="h-12 px-5 text-base"><Icon.SignUp data-icon="inline-start" class="size-5" aria-hidden="true" /> Join for free</Button>
			<Button href={demo} size="lg" variant="outline" class="h-12 px-5 text-base"><Icon.Workshop data-icon="inline-start" class="size-5" aria-hidden="true" /> See a sample workshop</Button>
		</div>
		<p class="text-muted-foreground text-base">Already a member? <a href="/login" class="text-foreground font-medium underline">Log in</a></p>
	</div>

	<!-- A logbook entry as a09f shows it: status, what was found, the photo with notes drawn on. -->
	<figure class="bg-card overflow-hidden rounded-xl border shadow-sm" aria-label="Example: a logbook entry with a marked-up photo">
		<div class="flex flex-wrap items-center gap-x-3 gap-y-1 border-b px-4 py-3">
			<span class="font-semibold">Marantz 2270</span>
			<span class="text-muted-foreground text-sm">Repair · stereo receiver, 1972</span>
			<span class="ml-auto inline-flex items-center gap-2 text-sm font-semibold"><span class="bg-primary size-2.5 rounded-full" aria-hidden="true"></span>Diagnosing</span>
		</div>
		<div class="space-y-3 p-4">
			<p class="text-base">ESR meter on the main filter caps: all three well out of spec.</p>
			<img
				src="/landing/annotated-photo.webp"
				srcset="/landing/annotated-photo-720.webp 720w, /landing/annotated-photo.webp 1200w"
				sizes="(min-width: 1024px) 560px, 100vw"
				width="1200"
				height="906"
				alt="Photo of a circuit board with swollen capacitors circled in red and ESR readings written next to each one"
				class="w-full rounded-md border"
				fetchpriority="high"
			/>
			<p class="text-muted-foreground flex flex-wrap items-center gap-x-4 gap-y-1 text-sm">
				<span class="inline-flex items-center gap-1.5"><Icon.Annotate class="size-4" aria-hidden="true" />Drawn on the photo</span>
				<span class="inline-flex items-center gap-1.5"><Icon.Tool class="size-4" aria-hidden="true" />ESR meter</span>
			</p>
		</div>
	</figure>
</section>

<!-- 2. The problem, in one line. -->
<section class="bg-muted/50 my-6 rounded-xl border px-5 py-6 sm:px-8" aria-labelledby="why-title">
	<h2 id="why-title" class="text-xl font-semibold sm:text-2xl">Your notes are everywhere but where you need them</h2>
	<p class="text-muted-foreground mt-2 max-w-3xl text-lg">
		Photos in the phone’s gallery, readings in a chat, the fix on a scrap of paper. Six months later the same radio is back
		and nobody remembers what was changed. a09f keeps all of it in one dated logbook per device.
	</p>
</section>

<!-- 3. What it does: each feature with something to look at. -->
<section class="space-y-16 py-10 sm:space-y-20" aria-labelledby="features-title">
	<h2 id="features-title" class="sr-only">What you can do</h2>

	<div class="grid items-center gap-8 lg:grid-cols-2 lg:gap-12">
		<div class="space-y-4">
			<p class="text-primary flex items-center gap-2 text-sm font-semibold tracking-wide uppercase"><Icon.Logbook class="size-5" aria-hidden="true" />Logbook</p>
			<h3 class="text-2xl font-bold sm:text-3xl">The whole repair, step by step</h3>
			<p class="text-muted-foreground text-lg">Each device and project gets its own timeline. Every entry says where the job stands, so you see at a glance what waits for parts and what is ready to go back.</p>
			<ul class="space-y-2 text-base">
				{@render check('Status on every entry: received, diagnosing, in repair, testing, done')}
				{@render check('Photos, drawings, measurements and serial output as code, PDFs and logs')}
				{@render check('Tools and parts used, taken off your stock as you go')}
			</ul>
		</div>
		<ol class="bg-card space-y-0 rounded-xl border p-4 sm:p-5" aria-label="Example: the logbook of a valve radio repair">
			{#each timeline as e, i (e.date)}
				<li class="relative flex gap-3 pb-5 last:pb-0">
					{#if i < timeline.length - 1}<span class="bg-border absolute top-4 bottom-0 left-[5px] w-0.5" aria-hidden="true"></span>{/if}
					<span class="relative mt-1.5 size-3 shrink-0 rounded-full {e.status === 'Done' ? 'bg-green-600' : 'bg-primary'}" aria-hidden="true"></span>
					<div class="min-w-0 space-y-1">
						<p class="text-muted-foreground text-sm"><span class="look-mono">{e.date}</span> · <span class="text-foreground font-medium">{e.status}</span></p>
						<p class="text-base">{e.text}</p>
						{#if e.sketch}
							<img src="/landing/circuit-sketch.webp" width="1000" height="633" loading="lazy" alt="" class="mt-2 w-40 rounded-md border bg-white sm:w-48" />
						{/if}
					</div>
				</li>
			{/each}
		</ol>
	</div>

	<div class="grid items-center gap-8 lg:grid-cols-2 lg:gap-12">
		<div class="space-y-4 lg:order-2">
			<p class="text-primary flex items-center gap-2 text-sm font-semibold tracking-wide uppercase"><Icon.Draw class="size-5" aria-hidden="true" />Drawing</p>
			<h3 class="text-2xl font-bold sm:text-3xl">Draw on photos, sketch the circuit</h3>
			<p class="text-muted-foreground text-lg">Circle the cracked joint, write the reading next to the test point, sketch the part of the circuit you are chasing. Open the drawing again later and change it.</p>
			<ul class="space-y-2 text-base">
				{@render check('Mark up any photo in the logbook, with a finger, a pen or a mouse')}
				{@render check('30 electronics symbols ready to drop in: resistors to op-amps')}
				{@render check('A quick log from the + button: write and draw first, choose the device later')}
			</ul>
		</div>
		<figure class="lg:order-1">
			<img src="/landing/pump-sketch.webp" width="1000" height="628" loading="lazy" alt="Circuit sketch of a pump driver: a logic-level MOSFET switching a 5 V pump, with a flyback diode across it and a handwritten note in red on why the diode is there" class="w-full rounded-xl border bg-white shadow-sm" />
		</figure>
	</div>

	<div class="grid items-center gap-8 lg:grid-cols-2 lg:gap-12">
		<div class="space-y-4">
			<p class="text-primary flex items-center gap-2 text-sm font-semibold tracking-wide uppercase"><Icon.Workshop class="size-5" aria-hidden="true" />Workshop</p>
			<h3 class="text-2xl font-bold sm:text-3xl">Your bench, alone or with friends</h3>
			<p class="text-muted-foreground text-lg">A workshop holds your repairs, projects, tools and parts. Invite others and decide who can see it.</p>
			<ul class="space-y-2 text-base">
				{@render check('Repairs for customers or your own collection, with the owner’s details kept to the workshop')}
				{@render check('Parts in stock, bills of materials and one shopping list')}
				{@render check('Public, a09f members only, or private')}
			</ul>
		</div>
		<div class="bg-card rounded-xl border p-4 sm:p-5" aria-hidden="true">
			<p class="mb-3 flex items-center gap-2 font-semibold"><Icon.Workshop class="size-5" />Your workshop</p>
			<ul class="grid gap-2 sm:grid-cols-2">
				{#each [{ icon: Icon.Device, label: 'Repairs', n: 32 }, { icon: Icon.Project, label: 'Projects', n: 6 }, { icon: Icon.Tool, label: 'Tools', n: 23 }, { icon: Icon.Part, label: 'Parts', n: 85 }, { icon: Icon.Shopping, label: 'Shopping list', n: 7 }, { icon: Icon.UnfinishedLogs, label: 'Unfinished', n: 2 }] as row (row.label)}
					<li class="bg-background flex items-center gap-3 rounded-lg border px-3 py-2.5">
						<row.icon class="text-muted-foreground size-5" />
						<span class="flex-1">{row.label}</span>
						<span class="bg-muted rounded-full px-2 py-0.5 text-sm font-semibold tabular-nums">{row.n}</span>
					</li>
				{/each}
			</ul>
			<p class="text-muted-foreground mt-3 flex flex-wrap gap-2 text-sm">
				<span class="inline-flex items-center gap-1 rounded-full border px-2.5 py-0.5"><Icon.Discover class="size-3.5" />Public</span>
				<span class="inline-flex items-center gap-1 rounded-full border px-2.5 py-0.5"><Icon.People class="size-3.5" />a09f members</span>
				<span class="inline-flex items-center gap-1 rounded-full border px-2.5 py-0.5"><Icon.Private class="size-3.5" />Private</span>
			</p>
		</div>
	</div>

	<div class="grid items-center gap-8 lg:grid-cols-2 lg:gap-12">
		<div class="space-y-4 lg:order-2">
			<p class="text-primary flex items-center gap-2 text-sm font-semibold tracking-wide uppercase"><Icon.HelpWanted class="size-5" aria-hidden="true" />Community</p>
			<h3 class="text-2xl font-bold sm:text-3xl">Stuck? Someone has seen it before</h3>
			<p class="text-muted-foreground text-lg">Ask for help on a repair and it shows up for everyone on a09f, with your photos and logbook as context. Mark the answer that solved it, so the next person finds it too.</p>
			<ul class="space-y-2 text-base">
				{@render check('Help requests with the whole logbook behind them')}
				{@render check('Comments, likes and posts from the bench in the feed')}
				{@render check('Public workshops can be found on search engines')}
			</ul>
		</div>
		<div class="space-y-3 lg:order-1" aria-hidden="true">
			<div class="rounded-xl border border-amber-500/40 bg-amber-500/10 p-4">
				<p class="font-semibold">Plant watering timer</p>
				<p class="text-muted-foreground text-sm">Project · Ox Bit</p>
				<p class="mt-2 text-base">The ESP32 resets every time the pump relay switches. Powered from one 5 V USB supply.</p>
			</div>
			<div class="bg-card ml-6 rounded-xl border p-4">
				<p class="text-muted-foreground flex items-center gap-1.5 text-sm font-medium"><Icon.Reply class="size-4" />Answer</p>
				<p class="mt-1 text-base">“Flyback diode across the relay coil if the module has none, and give the pump its own supply with a common ground. A 470 µF cap at the ESP32’s 5 V pin helps too.”</p>
			</div>
		</div>
	</div>
</section>

<!-- 4. How to start. -->
<section class="border-t py-10" aria-labelledby="start-title">
	<h2 id="start-title" class="text-2xl font-bold sm:text-3xl">Start in three steps</h2>
	<ol class="mt-6 grid gap-4 md:grid-cols-3">
		{#each [{ icon: Icon.Workshop, title: 'Make a workshop', text: 'Your bench, a club or a repair shop. It takes a name.' }, { icon: Icon.Device, title: 'Add a device or project', text: 'Make, model, year, what is wrong with it, a photo.' }, { icon: Icon.NewEntry, title: 'Log as you work', text: 'Readings, photos, drawings, parts. Change the status as you go.' }] as step, i (step.title)}
			<li class="bg-card flex gap-4 rounded-xl border p-5">
				<span class="bg-primary text-primary-foreground grid size-10 shrink-0 place-items-center rounded-full text-lg font-bold" aria-hidden="true">{i + 1}</span>
				<div class="space-y-1">
					<p class="flex items-center gap-2 text-lg font-semibold"><step.icon class="text-muted-foreground size-5" aria-hidden="true" />{step.title}</p>
					<p class="text-muted-foreground text-base">{step.text}</p>
				</div>
			</li>
		{/each}
	</ol>
</section>

<!-- 5. The live site: who needs help, what people are working on. -->
{@render children?.()}

<!-- 6. Who it is for. -->
<section class="border-t py-10" aria-labelledby="who-title">
	<h2 id="who-title" class="text-2xl font-bold sm:text-3xl">Made for the people at the bench</h2>
	<ul class="mt-6 grid gap-4 md:grid-cols-3">
		{#each [{ icon: Icon.Project, title: 'Hobbyists and makers', text: 'Projects from idea to working, with wiring, code and a bill of materials that leaves the rest on the shopping list.' }, { icon: Icon.Service, title: 'Repair shops', text: 'Customer devices with owner and contact kept private, the services you offer, and a history to show when they come back.' }, { icon: Icon.History, title: 'Restorers and collectors', text: 'Vintage radios, amplifiers and test gear: every recap, alignment and calibration on record, with photos before and after.' }] as who (who.title)}
			<li class="bg-card space-y-2 rounded-xl border p-5">
				<who.icon class="text-primary size-7" aria-hidden="true" />
				<p class="text-lg font-semibold">{who.title}</p>
				<p class="text-muted-foreground text-base">{who.text}</p>
			</li>
		{/each}
	</ul>
</section>

<!-- 7. Questions before joining. -->
<section class="border-t py-10" aria-labelledby="faq-title">
	<h2 id="faq-title" class="text-2xl font-bold sm:text-3xl">Questions</h2>
	<div class="mt-6 divide-y rounded-xl border">
		{#each FAQ as f (f.q)}
			<details class="group px-4 py-1 sm:px-5">
				<summary class="flex cursor-pointer list-none items-center justify-between gap-4 py-3 text-lg font-medium [&::-webkit-details-marker]:hidden">
					{f.q}
					<Icon.Expand class="text-muted-foreground size-5 shrink-0 transition-transform group-open:rotate-180" aria-hidden="true" />
				</summary>
				<p class="text-muted-foreground pb-4 text-base">{f.a}</p>
			</details>
		{/each}
	</div>
</section>

<!-- 8. Once more: join. -->
<section class="bg-primary text-primary-foreground my-6 rounded-2xl px-6 py-10 text-center sm:px-10" aria-labelledby="join-title">
	<h2 id="join-title" class="text-2xl font-bold sm:text-3xl">Bring your next repair</h2>
	<p class="mx-auto mt-2 max-w-xl text-lg opacity-90">Make a workshop in a minute and start logging. Free.</p>
	<div class="mt-6 flex flex-wrap justify-center gap-3">
		<Button href="/signup" size="lg" variant="secondary" class="h-12 px-5 text-base"><Icon.SignUp data-icon="inline-start" class="size-5" aria-hidden="true" /> Join for free</Button>
		<Button href={demo} size="lg" variant="outline" class="h-12 border-current bg-transparent px-5 text-base text-current hover:bg-white/10 hover:text-current"><Icon.Workshop data-icon="inline-start" class="size-5" aria-hidden="true" /> See a sample workshop</Button>
	</div>
</section>
