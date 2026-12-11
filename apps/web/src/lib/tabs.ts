/**
 * For a .tabs-row that is wider than the screen (e.g. five workshop tabs on a
 * phone): keeps the current tab (aria-current) in view, and marks the sides
 * that have more tabs (data-more-left / data-more-right) so CSS fades them,
 * a hint that the row scrolls.
 *
 *   <nav class="tabs-row" use:scrollTabs={page.url.pathname}>
 *
 * The parameter only has to change on navigation, to bring the new tab in.
 */
export function scrollTabs(nav: HTMLElement, _key?: unknown) {
	const mark = () => {
		const more = nav.scrollWidth - nav.clientWidth;
		nav.toggleAttribute('data-more-left', more > 1 && nav.scrollLeft > 1);
		nav.toggleAttribute('data-more-right', more > 1 && nav.scrollLeft < more - 1);
	};
	const showCurrent = () => {
		const current = nav.querySelector<HTMLElement>('[aria-current="page"]');
		if (current && nav.scrollWidth > nav.clientWidth) {
			const left = current.offsetLeft - nav.offsetLeft;
			const right = left + current.offsetWidth;
			if (left < nav.scrollLeft) nav.scrollLeft = left - 8;
			else if (right > nav.scrollLeft + nav.clientWidth) nav.scrollLeft = right - nav.clientWidth + 8;
		}
		mark();
	};
	const resize = new ResizeObserver(showCurrent);
	resize.observe(nav);
	nav.addEventListener('scroll', mark, { passive: true });
	showCurrent();
	return {
		update: () => requestAnimationFrame(showCurrent),
		destroy() {
			resize.disconnect();
			nav.removeEventListener('scroll', mark);
		}
	};
}
