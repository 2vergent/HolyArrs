import { afterEach, describe, expect, it, vi } from 'vitest';
import { toasts } from '#lib/core/toasts.svelte.ts';
import { saveClick } from './save-click.ts';

const href = '/api/v1/titles/7/files/42/save';

function press(over: Partial<MouseEvent> = {}) {
	const e = { button: 0, defaultPrevented: false, currentTarget: { getAttribute: () => href }, preventDefault: vi.fn(), ...over };
	return e as unknown as MouseEvent & { preventDefault: ReturnType<typeof vi.fn> };
}

function page(answer: () => Promise<{ status: number }>) {
	const link = { href: '', download: false as unknown, click: vi.fn() };
	const ask = vi.fn(answer);
	vi.stubGlobal('fetch', ask);
	vi.stubGlobal('document', { createElement: () => link });
	return { link, ask };
}

describe('save click', () => {
	afterEach(() => {
		vi.unstubAllGlobals();
		vi.restoreAllMocks();
	});

	it('asks first, then saves a file that can be sent', async () => {
		const { link, ask } = page(async () => ({ status: 200 }));
		const push = vi.spyOn(toasts, 'push');
		const e = press();
		await saveClick(e);
		expect(e.preventDefault).toHaveBeenCalled();
		expect(ask).toHaveBeenCalledWith(href, expect.objectContaining({ method: 'HEAD' }));
		expect(link.href).toBe(href);
		expect(link.click).toHaveBeenCalledOnce();
		expect(push).not.toHaveBeenCalled();
	});

	it.each([401, 403, 404, 500, 502])('says so and downloads nothing on %i', async (status) => {
		const { link } = page(async () => ({ status }));
		const push = vi.spyOn(toasts, 'push');
		await saveClick(press());
		expect(link.click).not.toHaveBeenCalled();
		expect(push).toHaveBeenCalledWith(expect.any(String), 'fail', expect.anything());
		expect(push.mock.calls[0][0].includes('drive')).toBe(status === 404);
	});

	it('says so when HolyArrs does not answer', async () => {
		const { link } = page(async () => {
			throw new TypeError('offline');
		});
		const push = vi.spyOn(toasts, 'push');
		await saveClick(press());
		expect(link.click).not.toHaveBeenCalled();
		expect(push).toHaveBeenCalledOnce();
	});

	it('still saves when the question itself is not allowed by something in front', async () => {
		const { link } = page(async () => ({ status: 405 }));
		await saveClick(press());
		expect(link.click).toHaveBeenCalledOnce();
	});

	it.each([{ button: 1 }, { ctrlKey: true }, { metaKey: true }, { shiftKey: true }, { altKey: true }])('leaves %o to the browser', async (over) => {
		const { ask } = page(async () => ({ status: 200 }));
		const e = press(over);
		await saveClick(e);
		expect(e.preventDefault).not.toHaveBeenCalled();
		expect(ask).not.toHaveBeenCalled();
	});
});
