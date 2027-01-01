/** How many photos a logbook entry can have (the API checks it too: maxPhotosPerEntry). */
export const MAX_ENTRY_PHOTOS = 100;

/** How many parts a logbook entry can list, a line per place (the API checks it too: maxPartLines). */
export const MAX_ENTRY_PARTS = 50;

/** A purchase receipt: how many parts, how many photos and PDFs, and their size (the API checks them too: receipts.go). */
export const MAX_RECEIPT_LINES = 50;
export const MAX_RECEIPT_FILES = 10;
export const MAX_RECEIPT_FILE_BYTES = 15 * 1024 * 1024;

/** An invoice: how many lines (the API checks it too: maxInvoiceLines). */
export const MAX_INVOICE_LINES = 50;

/** How many attachments a logbook entry can have (the API checks it too: maxAttachmentsPerEntry). */
export const MAX_ENTRY_ATTACHMENTS = 20;

/** Maximum size of one logbook entry attachment (50 MB, matching maxLogAttachmentBytes). */
export const MAX_LOG_ATTACHMENT_BYTES = 50 * 1024 * 1024;

/** File extensions accepted for logbook entry attachments. */
export const ATTACHMENT_EXTENSIONS = [
	'.pdf',
	'.txt',
	'.log',
	'.csv',
	'.tsv',
	'.md',
	'.json',
	'.xml',
	'.yaml',
	'.yml',
	'.ini',
	'.cfg',
	'.conf',
	'.diff',
	'.patch',
	'.hex',
	'.s19',
	'.ino',
	'.py',
	'.c',
	'.cpp',
	'.h',
	'.sh',
	'.sql',
	'.zip',
	'.gz',
	'.tgz',
	'.bin',
	'.rom',
	'.eep',
	'.uf2',
	'.stl',
	'.step',
	'.stp',
	'.kicad_pcb',
	'.kicad_sch'
];

export const ATTACHMENT_ACCEPT = ATTACHMENT_EXTENSIONS.join(',');
