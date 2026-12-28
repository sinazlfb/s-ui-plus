import { i18n } from '@/locales'

const PERSIAN_DIGITS = '۰۱۲۳۴۵۶۷۸۹'
const ASCII_DIGIT = /[0-9]/g

// Persian reads its own numerals, so in Persian the panel's figures follow it.
export const toPersianDigits = (text: string): string =>
  text.replace(ASCII_DIGIT, d => PERSIAN_DIGITS[Number(d)])

// Content that is data rather than a figure — an edit box, a command, a log
// line, an icon ligature — stays exactly as it is written, or it would be
// changed the moment someone tried to copy or search it.
const SKIPPED_TAGS = new Set(['SCRIPT', 'STYLE', 'NOSCRIPT', 'TEXTAREA', 'INPUT', 'PRE', 'CODE'])

const ELEMENT_NODE = 1
const TEXT_NODE = 3
const FRAGMENT_NODE = 11
const SHOW_TEXT = 4

const skipped = (el: Element | null): boolean => {
  for (let cur = el; cur; cur = cur.parentElement) {
    if (SKIPPED_TAGS.has(cur.tagName)) return true
    if (cur.getAttribute('data-digits') === 'latin') return true
    if (cur.classList.contains('material-symbols-outlined')) return true
    if ((cur as HTMLElement).isContentEditable === true) return true
  }
  return false
}

const convertTextNode = (node: Text): void => {
  const value = node.nodeValue
  if (!value || !/[0-9]/.test(value)) return
  if (skipped(node.parentElement)) return
  node.nodeValue = toPersianDigits(value)
}

// Walks a subtree once, for the nodes that are already on the page when the
// panel opens.
export const convertTree = (root: Node): void => {
  if (root.nodeType === TEXT_NODE) {
    convertTextNode(root as Text)
    return
  }
  if (root.nodeType !== ELEMENT_NODE && root.nodeType !== FRAGMENT_NODE) return
  if (root.nodeType === ELEMENT_NODE && skipped(root as Element)) return
  if (typeof document === 'undefined') return
  const walker = document.createTreeWalker(root, SHOW_TEXT)
  let node = walker.nextNode()
  while (node) {
    convertTextNode(node as Text)
    node = walker.nextNode()
  }
}

// Anything the panel renders later (a refreshed figure, a notification or a
// dialog) goes through the same rule.
export const initPersianDigits = (): void => {
  if (i18n.global.locale.value !== 'fa') return
  if (typeof document === 'undefined' || typeof MutationObserver === 'undefined') return
  convertTree(document.body)
  const observer = new MutationObserver((records) => {
    for (const record of records) {
      if (record.type === 'characterData') {
        convertTextNode(record.target as Text)
      } else {
        record.addedNodes.forEach(node => convertTree(node))
      }
    }
  })
  observer.observe(document.body, { subtree: true, childList: true, characterData: true })
}
