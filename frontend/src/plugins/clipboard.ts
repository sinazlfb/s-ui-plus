// Copies text to the clipboard from a click handler. The panel may be opened
// over plain HTTP, where navigator.clipboard is absent, so the selection copy
// is the fallback. Its own answer is what says whether the copy happened:
// clipboard.js reported success as soon as the text had been selected, so a
// refused copy still raised the copied message.
export async function copyText(text: string): Promise<boolean> {
  if (window.isSecureContext && navigator.clipboard?.writeText) {
    try {
      await navigator.clipboard.writeText(text)
      return true
    } catch {
      // Refused without permission: the selection copy below still runs with
      // the click the caller came from.
    }
  }
  return copyBySelection(text)
}

// The selection copy: a temporary textarea is focused and selected, and the
// browser's own answer to the copy command is returned.
export function copyBySelection(text: string): boolean {
  const area = document.createElement('textarea')
  area.value = text
  area.setAttribute('readonly', '')
  area.dir = 'ltr'
  area.style.position = 'fixed'
  area.style.top = '0'
  area.style.left = '-9999px'
  area.style.opacity = '0'
  document.body.appendChild(area)

  const previousFocus = document.activeElement as HTMLElement | null
  const selection = document.getSelection()
  const previous = selection && selection.rangeCount > 0 ? selection.getRangeAt(0) : null

  area.focus()
  area.select()
  area.setSelectionRange(0, text.length)

  let copied: boolean
  try {
    copied = document.execCommand('copy')
  } catch {
    copied = false
  }

  document.body.removeChild(area)
  if (selection) {
    selection.removeAllRanges()
    if (previous) selection.addRange(previous)
  }
  if (previousFocus && typeof previousFocus.focus === 'function') previousFocus.focus()

  return copied
}
