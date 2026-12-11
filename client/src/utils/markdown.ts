import { marked } from 'marked'
import DOMPurify from 'dompurify'

marked.setOptions({
  gfm: true,
  breaks: true,
})

function looksLikeRelativeFilePath(s: string): boolean {
  const clean = s.trim().replace(/^[`'"]|[`'"]$/g, '').replace(/^\.\//, '')
  if (!clean || clean.startsWith('/') || clean.includes('..') || clean.includes('://')) return false
  return /^[A-Za-z0-9_.\-/]+\.[A-Za-z0-9]{1,10}$/.test(clean)
}

function normalizeWorkspaceHref(rawHref: string, label: string): { path: string; fallback: string } {
  let target = (rawHref || '').trim()
  if (target.startsWith('file://')) {
    try {
      target = decodeURIComponent(target.replace(/^file:\/\//i, ''))
    } catch {
      target = target.replace(/^file:\/\//i, '')
    }
    // Strip Windows leading slash before drive letter e.g. /C:/...
    if (/^\/[A-Za-z]:\//.test(target)) {
      target = target.slice(1)
    }
  }
  // Strip line-number fragment (#L10-L20) or query string
  target = target.split('#')[0].split('?')[0].trim()

  const cleanLabel = (label || '').trim().replace(/^[`'"]|[`'"]$/g, '').replace(/^\.\//, '')
  const labelIsRelFile = looksLikeRelativeFilePath(cleanLabel)

  // If href is an absolute path (e.g. /Users/.../wiim/NVDA.md) and the link label is
  // the clean workspace-relative suffix (wiim/NVDA.md), prefer the clean relative path!
  if (target && labelIsRelFile && (target.endsWith('/' + cleanLabel) || target === cleanLabel)) {
    return { path: cleanLabel, fallback: target }
  }

  if (target) {
    return {
      path: target.replace(/^\.\//, ''),
      fallback: labelIsRelFile ? cleanLabel : '',
    }
  }

  if (labelIsRelFile) {
    return { path: cleanLabel, fallback: '' }
  }

  return { path: '', fallback: '' }
}

/**
 * Renders Markdown safely to HTML:
 * - Converts relative paths, absolute workspace paths, and `file://` links into
 *   clickable `data-workspace-file` links (styled pink like BibleMate) that open in the Reader.
 * - Wraps every <table> in `.md-table-wrap` so wide tables scroll horizontally instead of
 *   squeezing column 1 into single-character wrapped lines.
 */
export function renderMarkdown(source: string): string {
  if (!source) return ''
  const rawHtml = marked.parse(source, { async: false }) as string

  // Allow file:// URLs through DOMPurify so we can rewrite them into safe in-app
  // data-workspace-file links instead of DOMPurify silently stripping href.
  const clean = DOMPurify.sanitize(rawHtml, {
    ALLOWED_URI_REGEXP: /^(?:(?:https?|mailto|tel|file):|[^a-z]|[a-z+.-]+(?:[^a-z+.:-]|$))/i,
    ADD_ATTR: ['target', 'rel', 'data-workspace-file', 'data-workspace-fallback'],
  })

  const container = document.createElement('div')
  container.innerHTML = clean

  // Link handling
  const anchors = container.querySelectorAll('a')
  anchors.forEach((a) => {
    const href = (a.getAttribute('href') || '').trim()
    if (href.startsWith('#')) return
    if (/^(https?:|mailto:|tel:)/i.test(href)) {
      a.setAttribute('target', '_blank')
      a.setAttribute('rel', 'noopener noreferrer')
      return
    }
    const { path, fallback } = normalizeWorkspaceHref(href, a.textContent || '')
    if (path) {
      a.setAttribute('href', '#')
      a.setAttribute('data-workspace-file', path)
      if (fallback) {
        a.setAttribute('data-workspace-fallback', fallback)
      }
      a.classList.add('ws-file-link')
    }
  })

  // Wrap tables in a responsive horizontal scroll container
  const tables = container.querySelectorAll('table')
  tables.forEach((table) => {
    const wrap = document.createElement('div')
    wrap.className = 'md-table-wrap'
    table.parentNode?.insertBefore(wrap, table)
    wrap.appendChild(table)
  })

  return container.innerHTML
}
