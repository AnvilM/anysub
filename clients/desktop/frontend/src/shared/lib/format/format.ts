import { useLanguage } from '@/shared/i18n'

// Read at each call, so that what is rendered follows the language.
const locale = () => useLanguage().language.value

const TIME_UNITS = [
  ['day', 86_400],
  ['hour', 3_600],
  ['minute', 60],
  ['second', 1],
] as const

const largestUnit = (seconds: number) => TIME_UNITS.find(([, size]) => seconds >= size) ?? TIME_UNITS[3]

export function number(value: number): string {
  return new Intl.NumberFormat(locale()).format(value)
}

/** The distance from `now` to a date, such as "5 minutes ago". */
export function relative(date: Date | number, now: number = Date.now()): string {
  const seconds = (Number(date) - now) / 1000
  const [unit, size] = largestUnit(Math.abs(seconds))
  return new Intl.RelativeTimeFormat(locale()).format(Math.trunc(seconds / size), unit)
}
