import i18n from '@src/i18n'

// Formats an amount in the given ISO 4217 currency, e.g. formatCurrency(12.5, 'EUR').
export function formatCurrency(amount, currencyCode, decimals) {
  const value = Number(amount) || 0
  try {
    return new Intl.NumberFormat(undefined, {
      style: 'currency',
      currency: currencyCode,
      minimumFractionDigits: decimals,
      maximumFractionDigits: decimals,
    }).format(value)
  } catch (e) {
    // Unknown or empty code: show the plain amount with the code.
    return currencyCode ? `${currencyCode} ${value.toFixed(2)}` : value.toFixed(2)
  }
}

// The name in the language of the user, e.g. "euro (EUR)".
export function currencyName(currencyCode) {
  const name = new Intl.DisplayNames([i18n.global.locale.value, 'en'], { type: 'currency' }).of(currencyCode)
  return name === currencyCode ? currencyCode : `${name} (${currencyCode})`
}
