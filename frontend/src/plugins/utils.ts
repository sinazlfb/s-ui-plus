import { i18n } from "@/locales"

export const FindDiff = {
  deepCompare(obj1: unknown, obj2: unknown): boolean {
    // Check if the types of both objects are the same
    if (typeof obj1 !== typeof obj2) {
      return false
    }
  
    // Check if both objects are arrays
    if (Array.isArray(obj1) && Array.isArray(obj2)) {
      if (obj1.length !== obj2.length) {
        return false
      }
  
      for (let i = 0; i < obj1.length; i++) {
        if (!this.deepCompare(obj1[i], obj2[i])) {
          return false
        }
      }
      return true
    }
  
    // Check if both objects are plain objects
    if (typeof obj1 === 'object' && typeof obj2 === 'object' && obj1 !== null && obj2 !== null) {
      const rec1 = obj1 as Record<string, unknown>
      const rec2 = obj2 as Record<string, unknown>
      const keys1 = Object.keys(rec1).filter(key => rec1[key] !== undefined)
      const keys2 = Object.keys(rec2).filter(key => rec2[key] !== undefined)
  
      if (keys1.length !== keys2.length) {
        return false
      }
  
      for (const key of keys1) {
        if (!keys2.includes(key) || !this.deepCompare(rec1[key], rec2[key])) {
          return false
        }
      }
      return true
    }
  
    // Check primitive values
    return obj1 === obj2
  },

  // changed returns the entries of current that differ from loaded. A form that
  // posts only these cannot undo a change made elsewhere since it was loaded.
  changed<T extends object>(current: T, loaded: Partial<T>): Partial<T> {
    return Object.fromEntries(
      Object.entries(current).filter(([key, value]) => !this.deepCompare(value, (loaded as Record<string, unknown>)[key]))
    ) as Partial<T>
  },
}

const ONE_KB = 1024
const ONE_MB = ONE_KB * 1024
const ONE_GB = ONE_MB * 1024
const ONE_TB = ONE_GB * 1024
const ONE_PB = ONE_TB * 1024

// A chart's axis has no room for the whole Persian unit word, so there it is
// written as its first letter (ک for کیلوبایت, م for مگابایت, گ for گیگابایت).
const unit = (key: string, compact: boolean): string => {
  const text = i18n.global.t(key)
  return compact && i18n.global.locale.value === 'fa' ? text.charAt(0) : text
}

export const HumanReadable = {
  sizeFormat(size:number, fix:number=2, compact:boolean=false) {
    if (!size || size<0) return "-"
    if (size < ONE_KB) {
        return size.toFixed(0) + " " + unit('stats.B', compact)
    } else if (size < ONE_MB) {
        return (size / ONE_KB).toFixed(fix) + " " + unit('stats.KB', compact)
    } else if (size < ONE_GB) {
        return (size / ONE_MB).toFixed(fix) + " " + unit('stats.MB', compact)
    } else if (size < ONE_TB) {
        return (size / ONE_GB).toFixed(fix) + " " + unit('stats.GB', compact)
    } else if (size < ONE_PB) {
        return (size / ONE_TB).toFixed(fix) + " " + unit('stats.TB', compact)
    } else {
        return (size / ONE_PB).toFixed(fix) + " " + unit('stats.PB', compact)
    }
  },
  packetFormat(size:number, fix:number=2, compact:boolean=false) {
    if (!size || size<0) return "-"
    if (size < 1000) {
        return size.toFixed(0) + " " + unit('stats.p', compact)
    } else if (size < 1000000) {
        return (size / 1000).toFixed(fix) + " " + unit('stats.Kp', compact)
    } else if (size < 1000000000) {
        return (size / 1000000).toFixed(fix) + " " + unit('stats.Mp', compact)
    } else {
        return (size / 1000000000).toFixed(fix) + " " + unit('stats.Gp', compact)
    }
  },
  formatSecond(second:number): string {
    if (!second || second<0) return "-"
    if (second < 60) {
        return second.toFixed(0) + i18n.global.t('date.s')
    } else if (second < 3600) {
        return (second / 60).toFixed(0) + i18n.global.t('date.m')
    } else if (second < 3600 * 24) {
        return (second / 3600).toFixed(0) + i18n.global.t('date.h')
    }
    const day = Math.floor(second / 3600 / 24)
    const remain = Math.floor((second/3600) - (day*24))
    return day + i18n.global.t('date.d') + (remain > 0 ? ' ' + remain + i18n.global.t('date.h') : '')
  },
  remainedDays(exp:number): string {
    if (exp == 0) return i18n.global.t('unlimited')
    const now = Date.now()/1000
    if (exp < now) return i18n.global.t('date.expired')
    return Math.floor((exp - now) / (3600*24)) + " " + i18n.global.t('date.d')
  }
}