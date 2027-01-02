<!--
  The home page for visitors (signed out): what a09f is for and what it
  does, shown with the product itself (a logbook entry with a photo marked
  up in the drawing editor, a circuit sketched with its symbols) rather than
  told. The live part of the site (who needs help, the feed) comes in as
  children, between the features and the questions.

  The two fields stand side by side: one example of each, never a mix in one
  picture, and what they show is in the demo workshops (DEMO). The pictures in
  /landing are drawings made with a09f's own editor:
  free photos (public domain, CC0) with notes added, sketches, and the outline
  of a car with its damage marked.
-->
<script module lang="ts">
	/** The public demo workshops to look around in: a bench (electronics) and a garage (a car, a motorcycle, and the car's radio). */
	export const DEMO = { bench: '/w/0xbit', garage: '/w/0xgarage' };

	/** The questions people ask before joining; also the page's FAQ schema. */
	export const FAQ: { q: string; a: string }[] = [
		{
			q: 'Is a09f free?',
			a: 'Yes. Joining is free, and so are workshops, logbooks, photos and drawings.'
		},
		{
			q: 'What is a09f for: electronics or vehicles?',
			a: 'Both, and they stay apart. A workshop works on electronics, on vehicles (cars, motorcycles and the like) or on both, and every repair, project, tool and part says which one it is for. You can look at one of the two only, everywhere on the site.'
		},
		{
			q: 'Who can see my workshop?',
			a: 'You choose for each workshop: public (anyone, also search engines), a09f members (anyone signed in) or private (only its members). The owner’s name and contact details, and a vehicle’s number plate and VIN, are only ever seen by the workshop’s own people.'
		},
		{
			q: 'Does it work on my phone, at the bench or under a car?',
			a: 'Yes. a09f runs in the browser on phones, tablets and computers: take a photo, mark it up with your finger or a pen, and it is in the logbook. Without a connection your entry waits on the phone and is sent later.'
		},
		{
			q: 'Do I have to choose the repair before writing anything down?',
			a: 'No. Start a quick log from the + button, write and draw straight away, and assign it to a repair or project later. Until then it waits under Unfinished in your workshop.'
		},
		{
			q: 'What goes into a logbook entry?',
			a: 'Text with a status (received, diagnosing, in repair, testing, done), photos and drawings, readings in a table, code blocks, attachments such as PDFs and logs, the hours it took, and the tools and parts used, which come off your stock.'
		}
	];
</script>

<script lang="ts">
	import type { Snippet } from 'svelte';
	import * as Icon from '#lib/icons.js';
	import { Button } from '#lib/components/ui/button/index.js';

	let { children }: { children?: Snippet } = $props();

	// What a09f looks like at first sight: a photo with the findings written on it, one of each field.
	const marked = [
		{
			name: 'Marantz 2270',
			what: 'Repair · stereo receiver, 1972',
			icon: Icon.Electronics,
			text: 'ESR meter on the main filter caps: all well out of spec.',
			picture: { name: 'electronics', width: 1008, height: 567, alt: 'Photo of a circuit board with swollen capacitors circled in red and ESR readings written next to them' }
		},
		{
			name: 'VW Beetle 1303',
			what: 'Restoration · car, 1973',
			icon: Icon.Car,
			text: 'Paint gauge along the right side: filler over an old patch.',
			picture: { name: 'vehicle', width: 1190, height: 669, alt: 'Photo of a rusty car with the rear fender, the door and the sill circled in red and the thickness of paint and filler written next to them' }
		}
	];

	// Two logbooks side by side: the bench's Grundig and the garage's Beetle.
	const logbooks = [
		{
			name: 'Grundig 5040',
			what: 'Electronics · tube radio',
			icon: Icon.Electronics,
			href: DEMO.bench,
			more: 'See the sample bench',
			entries: [
				{ date: 'Jan 14', status: 'Received', text: 'Unpacked and photographed. Hum on all bands, FM weak.' },
				{ date: 'Jan 15', status: 'Diagnosing', text: 'Main supply rail measures 310 V, should be about 280 V.', picture: { src: '/landing/circuit-sketch.webp', width: 1000, height: 633 } },
				{ date: 'Jan 24', status: 'Done', text: 'New rectifier, two coupling capacitors. Bias steady after an hour.' }
			]
		},
		{
			name: 'VW Beetle 1303',
			what: 'Vehicle · car, 1973',
			icon: Icon.Car,
			href: DEMO.garage,
			more: 'See the sample garage',
			entries: [
				{ date: 'Oct 2', status: 'Received', text: 'Comes home on a trailer after nine years outside. 128,400 km on the clock.' },
				{ date: 'Oct 9', status: 'Diagnosing', text: 'Both sills rusted through, the floor open at the front, filler over an old patch.', picture: { src: '/landing/body-map-640.webp', width: 640, height: 424 } },
				{ date: 'Dec 15', status: 'In repair', text: 'Left sill cut and welded in three parts. 37 h on the shell so far.' }
			]
		}
	];

	// A vehicle in pieces: what the bags, the parts sent out and the originality list keep.
	const pieces = [
		{ icon: Icon.Bag, title: 'Bag 5 · Door hinges, left', text: '6 bolts, 2 shims behind the upper hinge', where: 'Box A' },
		{ icon: Icon.SentOut, title: 'Bumpers, front and rear', text: 'At the chrome plater since Feb 7', where: 'Back by Apr 18' },
		{ icon: Icon.Originality, title: 'Windshield', text: 'Its date code fits the car', where: 'Original' },
		{ icon: Icon.Bag, title: 'Bag 8 · Cooling tin', text: '31 bolts, two lower pieces missing', where: 'Box C' }
	];
</script>

{#snippet check(text: string)}
	<li class="flex gap-2.5"><Icon.Accept class="text-primary mt-1 size-5 shrink-0" aria-hidden="true" /><span>{text}</span></li>
{/snippet}

<!-- 1. What it is, and a logbook entry of each field to show it (the words at the top: the pictures are taller than a laptop's screen). -->
<section class="grid items-start gap-8 py-6 sm:py-10 lg:grid-cols-[1fr_1.1fr] lg:gap-12">
	<div class="space-y-5 lg:pt-10">
		<p class="text-primary text-lg font-semibold sm:text-xl">For electronics, cars and motorcycles.</p>
		<h1 class="text-4xl leading-tight font-bold tracking-tight sm:text-5xl">
			The logbook for things worth fixing.
		</h1>
		<p class="text-muted-foreground max-w-xl text-lg sm:text-xl">
			For people who repair and restore with care, one step at a time: readings, photos you can draw on, sketches, parts
			and hours in one dated logbook. Keep it for yourself, run it with friends, or ask the community when you are stuck.
		</p>
		<div class="flex flex-wrap gap-3">
			<Button href="/signup" size="lg" class="h-12 px-5 text-base"><Icon.SignUp data-icon="inline-start" class="size-5" aria-hidden="true" /> Join for free</Button>
			<Button href={DEMO.bench} size="lg" variant="outline" class="h-12 px-5 text-base"><Icon.Electronics data-icon="inline-start" class="size-5" aria-hidden="true" /> A sample bench</Button>
			<Button href={DEMO.garage} size="lg" variant="outline" class="h-12 px-5 text-base"><Icon.Car data-icon="inline-start" class="size-5" aria-hidden="true" /> A sample garage</Button>
		</div>
		<p class="text-muted-foreground text-base">Already a member? <a href="/login" class="text-foreground font-medium underline">Log in</a></p>
	</div>

	<!-- A logbook entry of each field as a09f shows it: what it is, what was found, the photo with notes drawn on. -->
	<div class="grid gap-4 sm:grid-cols-2 lg:grid-cols-1">
		{#each marked as m, i (m.name)}
			<figure class="bg-card overflow-hidden rounded-xl border shadow-sm" aria-label="Example: a marked-up photo in the logbook of a {m.name}">
				<figcaption class="flex items-start gap-3 px-4 py-3">
					<m.icon class="text-muted-foreground mt-0.5 size-5 shrink-0" aria-hidden="true" />
					<span class="min-w-0">
						<span class="flex flex-wrap items-baseline gap-x-3"><span class="font-semibold">{m.name}</span><span class="text-muted-foreground text-sm">{m.what}</span></span>
						<span class="block text-base">{m.text}</span>
					</span>
				</figcaption>
				<img
					src={`/landing/marked-${m.picture.name}.webp`}
					srcset={`/landing/marked-${m.picture.name}-720.webp 720w, /landing/marked-${m.picture.name}.webp ${m.picture.width}w`}
					sizes="(min-width: 1024px) 590px, (min-width: 640px) 50vw, 100vw"
					width={m.picture.width}
					height={m.picture.height}
					alt={m.picture.alt}
					class="w-full border-t"
					fetchpriority={i === 0 ? 'high' : undefined}
				/>
			</figure>
		{/each}
	</div>
</section>

<!-- 2. The problem, in one line. -->
<section class="bg-muted/50 my-6 rounded-xl border px-5 py-6 sm:px-8" aria-labelledby="why-title">
	<h2 id="why-title" class="text-xl font-semibold sm:text-2xl">Your notes are everywhere but where you need them</h2>
	<p class="text-muted-foreground mt-2 max-w-3xl text-lg">
		Photos in the phone’s gallery, readings in a chat, the fix on a scrap of paper. Six months later the same radio is back
		and nobody remembers what was changed. Two winters later the car goes back together and nobody knows where the shims
		went. a09f keeps all of it in one dated logbook for each of them.
	</p>
</section>

<!-- 3. What it does: each feature with something to look at. -->
<section class="space-y-16 py-10 sm:space-y-20" aria-labelledby="features-title">
	<h2 id="features-title" class="sr-only">What you can do</h2>

	<div class="grid items-center gap-8 lg:grid-cols-2 lg:gap-12">
		<div class="space-y-4">
			<p class="text-primary flex items-center gap-2 text-sm font-semibold tracking-wide uppercase"><Icon.Logbook class="size-5" aria-hidden="true" />Logbook</p>
			<h3 class="text-2xl font-bold sm:text-3xl">The whole job, step by step</h3>
			<p class="text-muted-foreground text-lg">A radio on the bench for a week, a car in the garage for three years: each gets its own timeline. Every entry says where the job stands, so you see at a glance what waits for parts and what is ready to go back.</p>
			<ul class="space-y-2 text-base">
				{@render check('Status on every entry: received, diagnosing, in repair, testing, done')}
				{@render check('Photos, drawings and readings, checklists, manuals and logs')}
				{@render check('Hours, tools and parts used, taken off your stock as you go')}
			</ul>
		</div>
		<div class="grid gap-4 sm:grid-cols-2">
			{#each logbooks as b (b.name)}
				<section class="bg-card flex flex-col rounded-xl border" aria-label="Example: the logbook of a {b.name}">
					<p class="flex items-center gap-2 border-b px-4 py-3 leading-tight">
						<b.icon class="text-muted-foreground size-5 shrink-0" aria-hidden="true" />
						<span><span class="block font-semibold">{b.name}</span><span class="text-muted-foreground block text-sm">{b.what}</span></span>
					</p>
					<ol class="p-4">
						{#each b.entries as e, i (e.date)}
							<li class="relative flex gap-3 pb-5 last:pb-0">
								{#if i < b.entries.length - 1}<span class="bg-border absolute top-4 bottom-0 left-[5px] w-0.5" aria-hidden="true"></span>{/if}
								<span class="relative mt-1.5 size-3 shrink-0 rounded-full {e.status === 'Done' ? 'bg-green-600' : 'bg-primary'}" aria-hidden="true"></span>
								<div class="min-w-0 space-y-1">
									<p class="text-muted-foreground text-sm"><span class="look-mono">{e.date}</span> · <span class="text-foreground font-medium">{e.status}</span></p>
									<p class="text-base">{e.text}</p>
									{#if e.picture}
										<img src={e.picture.src} width={e.picture.width} height={e.picture.height} loading="lazy" alt="" class="mt-2 w-40 rounded-md border bg-white sm:w-full" />
									{/if}
								</div>
							</li>
						{/each}
					</ol>
					<a href={b.href} class="hover:bg-muted mt-auto flex min-h-11 items-center gap-2 border-t px-4 py-2 text-base font-medium"><Icon.Workshop class="size-5" aria-hidden="true" />{b.more}</a>
				</section>
			{/each}
		</div>
	</div>

	<div class="grid items-center gap-8 lg:grid-cols-2 lg:gap-12">
		<div class="space-y-4 lg:order-2">
			<p class="text-primary flex items-center gap-2 text-sm font-semibold tracking-wide uppercase"><Icon.Draw class="size-5" aria-hidden="true" />Drawing</p>
			<h3 class="text-2xl font-bold sm:text-3xl">Draw on photos, sketch the circuit, map the rust</h3>
			<p class="text-muted-foreground text-lg">Circle the cracked joint, write the reading next to the test point, sketch the part of the circuit you are chasing. On a car or motorcycle, mark the rust, the filler and the dents on its outline. Open the drawing again later and change it.</p>
			<ul class="space-y-2 text-base">
				{@render check('Mark up any photo in the logbook, with a finger, a pen or a mouse')}
				{@render check('For electronics: 30 symbols ready to drop in, from resistors to op-amps')}
				{@render check('For vehicles: outlines of a car and a motorcycle, with marks for rust, filler, dents, cracks and welds')}
				{@render check('A quick log from the + button: write and draw first, choose the repair later')}
			</ul>
		</div>
		<figure class="grid gap-4 lg:order-1">
			<img
				src="/landing/body-map.webp"
				srcset="/landing/body-map-640.webp 640w, /landing/body-map.webp 1200w"
				sizes="(min-width: 1024px) 500px, 100vw"
				width="1200"
				height="795"
				loading="lazy"
				alt="Outline of a car from all sides with colored marks on it: rust along both sills and in the floor, filler over an old patch at the rear, a dent in the door"
				class="w-full rounded-xl border bg-white shadow-sm"
			/>
			<img src="/landing/pump-sketch.webp" width="1000" height="628" loading="lazy" alt="Circuit sketch of a pump driver: a logic-level MOSFET switching a 5 V pump, with a flyback diode across it and a handwritten note in red on why the diode is there" class="w-full rounded-xl border bg-white shadow-sm" />
		</figure>
	</div>

	<div class="grid items-center gap-8 lg:grid-cols-2 lg:gap-12">
		<div class="space-y-4">
			<p class="text-primary flex items-center gap-2 text-sm font-semibold tracking-wide uppercase"><Icon.Car class="size-5" aria-hidden="true" />Vehicles</p>
			<h3 class="text-2xl font-bold sm:text-3xl">In a thousand pieces, and none of them lost</h3>
			<p class="text-muted-foreground text-lg">A restoration comes apart in a month and goes together over years. a09f remembers which bag holds which bolts, who has the bumpers, and what on the car is still original.</p>
			<ul class="space-y-2 text-base">
				{@render check('Numbered bags with photos, and labels to print with a QR code')}
				{@render check('Parts sent out to a plater, a painter or a machine shop, with a reminder when they are late')}
				{@render check('What is original, what was restored and what is new, and how one can tell')}
				{@render check('Odometer readings with the entries; plate, VIN and engine number kept to the workshop’s people')}
			</ul>
		</div>
		<ul class="bg-card divide-y rounded-xl border" aria-label="Example: a car in pieces">
			{#each pieces as it (it.title)}
				<li class="flex items-start gap-3 px-4 py-3.5">
					<it.icon class="text-muted-foreground mt-0.5 size-5 shrink-0" aria-hidden="true" />
					<div class="min-w-0 flex-1">
						<p class="text-base font-medium">{it.title}</p>
						<p class="text-muted-foreground text-sm">{it.text}</p>
					</div>
					<span class="look-mono shrink-0 border px-2 py-0.5 text-sm">{it.where}</span>
				</li>
			{/each}
		</ul>
	</div>

	<div class="grid items-center gap-8 lg:grid-cols-2 lg:gap-12">
		<div class="space-y-4 lg:order-2">
			<p class="text-primary flex items-center gap-2 text-sm font-semibold tracking-wide uppercase"><Icon.Workshop class="size-5" aria-hidden="true" />Workshop</p>
			<h3 class="text-2xl font-bold sm:text-3xl">Your bench or garage, alone or with friends</h3>
			<p class="text-muted-foreground text-lg">A workshop holds your repairs, projects, tools and parts, for electronics, for vehicles or for both. Invite others and decide who can see it.</p>
			<ul class="space-y-2 text-base">
				{@render check('Repairs for customers or your own collection, with the owner’s details kept to the workshop')}
				{@render check('Parts in stock, bills of materials and one shopping list')}
				{@render check('Public, a09f members only, or private')}
			</ul>
		</div>
		<div class="bg-card rounded-xl border p-4 sm:p-5 lg:order-1" aria-hidden="true">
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
		<div class="space-y-4">
			<p class="text-primary flex items-center gap-2 text-sm font-semibold tracking-wide uppercase"><Icon.HelpWanted class="size-5" aria-hidden="true" />Community</p>
			<h3 class="text-2xl font-bold sm:text-3xl">Stuck? Someone has seen it before</h3>
			<p class="text-muted-foreground text-lg">Ask for help on a repair and it shows up for everyone on a09f, with your photos and logbook as context. Mark the answer that solved it, so the next person finds it too.</p>
			<ul class="space-y-2 text-base">
				{@render check('Help requests with the whole logbook behind them')}
				{@render check('A page for every model, from a Marantz 2270 to a BMW E30: what usually goes wrong and what fixed it')}
				{@render check('Follow a restoration, a workshop or a model and hear when something happens')}
				{@render check('Public workshops can be found on search engines')}
			</ul>
		</div>
		<div class="space-y-3" aria-hidden="true">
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
		{#each [{ icon: Icon.Workshop, title: 'Make a workshop', text: 'Your bench, your garage or a club. It takes a name.' }, { icon: Icon.Device, title: 'Add what you work on', text: 'A radio, a car, a build of your own: make, model, year, what is wrong with it, a photo.' }, { icon: Icon.NewEntry, title: 'Log as you work', text: 'Readings, photos, drawings, parts. Change the status as you go.' }] as step, i (step.title)}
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
	<h2 id="who-title" class="text-2xl font-bold sm:text-3xl">Made for people who take the time</h2>
	<ul class="mt-6 grid gap-4 sm:grid-cols-2">
		{#each [{ icon: Icon.Electronics, title: 'Collectors of radios, hi-fi and test gear', text: 'Every recap, alignment and calibration on record, with photos before and after.' }, { icon: Icon.Car, title: 'Car and motorcycle restorers', text: 'From the barn to the first drive: bodywork, engine, wiring and trim in one logbook, in pictures your club will want to see.' }, { icon: Icon.Project, title: 'Hobbyists and makers', text: 'Projects from idea to working, with wiring, code and a bill of materials that leaves the rest on the shopping list.' }, { icon: Icon.Service, title: 'Specialists', text: 'Calibration, tube amplifiers, carburetors, upholstery: the services you offer, customers’ details kept private, and the history when a job comes back.' }] as who (who.title)}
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
	<h2 id="join-title" class="text-2xl font-bold sm:text-3xl">Bring the next thing worth fixing</h2>
	<p class="mx-auto mt-2 max-w-xl text-lg opacity-90">Make a workshop in a minute and start logging. Free.</p>
	<div class="mt-6 flex flex-wrap justify-center gap-3">
		<Button href="/signup" size="lg" variant="secondary" class="h-12 px-5 text-base"><Icon.SignUp data-icon="inline-start" class="size-5" aria-hidden="true" /> Join for free</Button>
		{#each [{ href: DEMO.bench, icon: Icon.Electronics, label: 'A sample bench' }, { href: DEMO.garage, icon: Icon.Car, label: 'A sample garage' }] as d (d.href)}
			<Button href={d.href} size="lg" variant="outline" class="h-12 border-current bg-transparent px-5 text-base text-current hover:bg-white/10 hover:text-current"><d.icon data-icon="inline-start" class="size-5" aria-hidden="true" /> {d.label}</Button>
		{/each}
	</div>
</section>
