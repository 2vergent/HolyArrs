import { t } from '#lib/core/i18n/i18n.svelte.ts';
import { toasts } from '#lib/core/toasts.svelte.ts';

/** A click on a Save to device link: asks whether the file can be sent before the browser starts, so a save that can't happen says so in the app instead of leaving a failed download. */
export async function saveClick(e: MouseEvent): Promise<void> {
	// Opening in a new tab and "save link as" stay the browser's own.
	if (e.defaultPrevented || e.button !== 0 || e.ctrlKey || e.metaKey || e.shiftKey || e.altKey) return;
	const href = (e.currentTarget as HTMLAnchorElement).getAttribute('href');
	if (!href) return;
	e.preventDefault();
	let status: number;
	try {
		status = (await fetch(href, { method: 'HEAD', credentials: 'same-origin', cache: 'no-store' })).status;
	} catch {
		toasts.push(t('mediafiles.save.failed'), 'fail', { body: t('core.api.notAnswering') });
		return;
	}
	// The server answers 404 for a file that is gone or can't be read, and says no more.
	if (status === 404) toasts.push(t('mediafiles.save.missing'), 'fail', {});
	else if (status === 401 || status === 403 || status >= 500) toasts.push(t('mediafiles.save.failed'), 'fail', {});
	else {
		const link = document.createElement('a');
		link.href = href;
		link.download = '';
		link.click();
	}
}
