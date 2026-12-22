import { describe, expect, it } from 'vitest';

import { isIosDevice, pushGuidance, pushSupported, urlBase64ToUint8Array } from './pwa';

describe('pwa helpers', () => {
	it('converts a base64url VAPID key to bytes', () => {
		const bytes = urlBase64ToUint8Array('AQIDBA');
		expect(Array.from(bytes)).toEqual([1, 2, 3, 4]);
	});

	it('detects iOS user agents', () => {
		expect(isIosDevice('Mozilla/5.0 (iPhone; CPU iPhone OS 17_0 like Mac OS X)')).toBe(true);
		expect(isIosDevice('Mozilla/5.0 (Windows NT 10.0; Win64; x64)')).toBe(false);
	});

	it('explains the iOS install caveat and server configuration', () => {
		expect(
			pushGuidance({ ios: true, standalone: false, supported: false, configured: true })
		).toContain('Add to Home Screen');
		expect(
			pushGuidance({ ios: false, standalone: true, supported: true, configured: false })
		).toContain('not configured');
		expect(
			pushGuidance({ ios: true, standalone: true, supported: true, configured: true })
		).toContain('native notifications');
	});

	it('reports push capability safely in test environments', () => {
		expect(typeof pushSupported()).toBe('boolean');
	});
});
