import { createI18n } from 'vue-i18n'
import en from './en'
const loaders = {
  fa: () => import('./fa'),
  vi: () => import('./vi'),
  zhHans: () => import('./zhcn'),
  zhHant: () => import('./zhtw'),
  ru: () => import('./ru'),
}
const messages = { en }


// A stored locale this build has no messages for (another build's, or edited
// by hand) would render English through fallbackLocale while every Intl
// consumer and the page's lang went on naming it.
const stored = localStorage.getItem("locale")

export const i18n = createI18n({
  legacy: false,
  locale: 'en',
  fallbackLocale: 'en',
  messages,
})

// Load the selected locale before mounting or switching the visible UI.
// A failed request does not replace the current language or its saved choice.
export async function ensureLocale(locale: string): Promise<boolean> {
  if (locale === 'en') return true
  if (!Object.hasOwn(loaders, locale)) return false
  if (i18n.global.availableLocales.includes(locale as any)) return true
  try {
    const mod = await loaders[locale as keyof typeof loaders]()
    i18n.global.setLocaleMessage(locale as any, mod.default as any)
    return true
  } catch (error) {
    console.warn('[2s-ui] locale load failed', locale, error)
    return false
  }
}

export async function initLocale() {
  if (stored && await ensureLocale(stored)) i18n.global.locale.value = stored as any
}

// Must be read per call, not snapshotted: setLocale() only assigns to
// i18n.global.locale, so a value captured at module load leaves every Intl and
// toLocale* consumer formatting in whichever language the tab was opened in.
export const intlLocale = () => {
  const l = i18n.global.locale.value
  switch (l) {
    case "zhHans":
      return "zh-cn"
    case "zhHant":
      return "zh-tw"
    default:
      return l
  }
}
