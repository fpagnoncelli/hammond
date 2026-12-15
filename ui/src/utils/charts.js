import { byTank } from "./mileage";

const monthOf = (date) => String(date).slice(0, 7);

// Fuel and other spending per month, in the currency used most, without gaps.
export function monthlySpend(fillups, expenses) {
  const entries = [
    ...fillups.map((f) => ({
      month: monthOf(f.date),
      currency: f.currency,
      fuel: f.totalAmount,
      other: 0,
    })),
    ...expenses.map((e) => ({
      month: monthOf(e.date),
      currency: e.currency,
      fuel: 0,
      other: e.amount,
    })),
  ];
  if (!entries.length) return { currency: null, months: [] };
  const counts = new Map();
  for (const { currency } of entries)
    counts.set(currency, (counts.get(currency) || 0) + 1);
  const currency = [...counts].sort((a, b) => b[1] - a[1])[0][0];
  const totals = new Map();
  for (const e of entries.filter((e) => e.currency === currency)) {
    const t = totals.get(e.month) || { fuel: 0, other: 0 };
    t.fuel += e.fuel;
    t.other += e.other;
    totals.set(e.month, t);
  }
  const keys = [...totals.keys()].sort();
  const months = [];
  const day = new Date(`${keys[0]}-01T00:00:00Z`);
  for (
    let month = keys[0];
    month <= keys.at(-1);
    month = day.toISOString().slice(0, 7)
  ) {
    months.push({ month, ...(totals.get(month) || { fuel: 0, other: 0 }) });
    day.setUTCMonth(day.getUTCMonth() + 1);
  }
  return { currency, months };
}

// The price paid per unit over time, one series per tank, oldest first.
export function unitPrices(vehicle, fillups) {
  const priced = fillups
    .filter((f) => f.perUnitPrice > 0)
    .sort((a, b) => new Date(a.date) - new Date(b.date));
  return byTank(vehicle, priced).map(({ name, entries }) => ({
    name,
    points: entries.map((f) => ({ date: f.date, price: f.perUnitPrice })),
  }));
}
