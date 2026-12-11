/**
 * QR codes for printed labels, drawn on the server as SVG (no JavaScript
 * needed to print). The SVG scales to its box.
 */
import { renderSVG } from 'uqr';

export function qrSvg(text: string): string {
	return renderSVG(text, { border: 1, ecc: 'M' }).replace('<svg ', '<svg width="100%" height="100%" aria-hidden="true" ');
}
