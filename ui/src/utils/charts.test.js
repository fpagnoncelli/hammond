import { describe, expect, it } from "vitest";
import { monthlySpend, unitPrices } from "./charts";

describe("monthlySpend", () => {
  it("sums fuel and other costs per month, filling the gaps", () => {
    const fillups = [
      { date: "2026-01-10T12:00:00Z", currency: "EUR", totalAmount: 50 },
      { date: "2026-03-02T12:00:00Z", currency: "EUR", totalAmount: 40 },
      { date: "2026-03-20T12:00:00Z", currency: "CHF", totalAmount: 99 },
    ];
    const expenses = [
      { date: "2026-01-31T12:00:00Z", currency: "EUR", amount: 200 },
    ];
    expect(monthlySpend(fillups, expenses)).toEqual({
      currency: "EUR",
      months: [
        { month: "2026-01", fuel: 50, other: 200 },
        { month: "2026-02", fuel: 0, other: 0 },
        { month: "2026-03", fuel: 40, other: 0 },
      ],
    });
  });
  it("crosses the year", () => {
    const fillups = [
      { date: "2025-12-01", currency: "EUR", totalAmount: 1 },
      { date: "2026-01-01", currency: "EUR", totalAmount: 2 },
    ];
    expect(monthlySpend(fillups, []).months.map((m) => m.month)).toEqual([
      "2025-12",
      "2026-01",
    ]);
  });
});

describe("unitPrices", () => {
  it("gives one series per tank, oldest first", () => {
    const fillups = [
      { date: "2026-02-01", perUnitPrice: 0.8, fuelSubType: "LPG" },
      { date: "2026-01-01", perUnitPrice: 1.9, fuelSubType: "Petrol" },
      { date: "2026-01-15", perUnitPrice: 0.7, fuelSubType: "LPG" },
      { date: "2026-01-20", perUnitPrice: 0, fuelSubType: "LPG" },
    ];
    const series = unitPrices({ separateTanks: true }, fillups);
    expect(series.map((s) => [s.name, s.points.map((p) => p.price)])).toEqual([
      ["LPG", [0.7, 0.8]],
      ["Petrol", [1.9]],
    ]);
  });
});
