// Formats an amount in the given ISO 4217 currency, e.g. formatCurrency(12.5, 'EUR').
export function formatCurrency(amount, currencyCode) {
  const value = Number(amount) || 0
  try {
    return new Intl.NumberFormat(undefined, { style: 'currency', currency: currencyCode }).format(value)
  } catch (e) {
    // Unknown or empty code: show the plain amount with the code.
    return currencyCode ? `${currencyCode} ${value.toFixed(2)}` : value.toFixed(2)
  }
}
