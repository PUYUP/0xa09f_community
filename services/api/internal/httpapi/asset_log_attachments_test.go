package httpapi

import "testing"

func TestAttachmentExt(t *testing.T) {
	allowed := []string{"boot.log", "notes.TXT", "schematic.pdf", "dump.bin", "archive.zip", "trace.csv", "board.kicad_pcb"}
	for _, name := range allowed {
		if _, _, ok := attachmentExt(name); !ok {
			t.Errorf("expected %q to be allowed", name)
		}
	}
	disallowed := []string{"payload.exe", "page.html", "icon.svg", "script.js", "noext", ".hidden"}
	for _, name := range disallowed {
		if _, _, ok := attachmentExt(name); ok {
			t.Errorf("expected %q to be disallowed", name)
		}
	}
}

func TestValidAttachmentHead(t *testing.T) {
	_, pdfRule, _ := attachmentExt("a.pdf")
	if !validAttachmentHead(pdfRule, []byte("%PDF-1.7\n...")) {
		t.Error("valid PDF header rejected")
	}
	if validAttachmentHead(pdfRule, []byte("not a pdf")) {
		t.Error("invalid PDF header accepted")
	}

	_, txtRule, _ := attachmentExt("a.log")
	if !validAttachmentHead(txtRule, []byte("2026-12-14 OK\n")) {
		t.Error("valid text file rejected")
	}
	if validAttachmentHead(txtRule, []byte("ELF\x00binary")) {
		t.Error("binary with NUL byte accepted as text")
	}

	_, zipRule, _ := attachmentExt("a.zip")
	if !validAttachmentHead(zipRule, []byte{'P', 'K', 3, 4}) {
		t.Error("valid zip header rejected")
	}
	if validAttachmentHead(zipRule, []byte("plain text")) {
		t.Error("non-zip accepted as zip")
	}
}

func TestCleanAndSafeAttachmentName(t *testing.T) {
	if got := cleanAttachmentName(`C:\logs\boot  log.txt`, ".txt"); got != "boot log.txt" {
		t.Errorf("cleanAttachmentName = %q", got)
	}
	if got := safeAttachmentStorageName("my weird file (1).log", ".log"); got != "my-weird-file-1.log" {
		t.Errorf("safeAttachmentStorageName = %q", got)
	}
}
