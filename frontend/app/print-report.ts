export function escapeHTML(value: string) {
  return value.replace(/[&<>"']/g, (character) => {
    const entities: Record<string, string> = {
      '&': '&amp;',
      '<': '&lt;',
      '>': '&gt;',
      '"': '&quot;',
      "'": '&#39;',
    };
    return entities[character];
  });
}

export function openPrintableReport(title: string, content: string) {
  const reportWindow = window.open('', '_blank');
  if (!reportWindow) {
    throw new Error('Jendela cetak diblokir browser. Izinkan pop-up lalu coba lagi.');
  }

  reportWindow.document.write(`<!doctype html>
    <html lang="id">
      <head>
        <meta charset="utf-8">
        <title>${escapeHTML(title)}</title>
        <style>
          body { font: 12px Arial, sans-serif; color: #172033; margin: 28px; }
          h1 { font-size: 22px; margin: 0 0 8px; }
          h2 { font-size: 16px; margin: 24px 0 8px; }
          p { line-height: 1.5; }
          table { width: 100%; border-collapse: collapse; margin: 10px 0 18px; }
          th, td { border: 1px solid #cbd2df; padding: 7px; text-align: left; vertical-align: top; }
          th { background: #f2f4f8; }
          .muted { color: #687386; }
          @media print { body { margin: 12mm; } tr { break-inside: avoid; } }
        </style>
      </head>
      <body><h1>${escapeHTML(title)}</h1>${content}</body>
    </html>`);
  reportWindow.document.close();
  reportWindow.focus();
  reportWindow.print();
}
