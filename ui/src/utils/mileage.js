export const mileageUnits = {
  litre_100km: "L/100km",
  km_litre: "km/L",
  mpg: "mpg US",
  mpg_uk: "mpg UK",
};

// Fuels not sold by volume keep their unit, e.g. kWh/100km instead of L/100km.
const otherUnits = { kilowatthour: "kWh", kilogram: "kg", minutes: "min" };

export function mileageUnit(option, fuelUnit) {
  const unit = otherUnits[fuelUnit];
  if (!unit) return mileageUnits[option];
  return (
    { litre_100km: `${unit}/100km`, km_litre: `km/${unit}` }[option] ||
    `mi/${unit}`
  );
}

export const tankOf = (entry) => (entry.fuelSubType || "").trim().toLowerCase();

// The fillups or mileages of each tank, the most used first.
export function byTank(vehicle, entries) {
  if (!vehicle.separateTanks) return [{ name: "", entries }];
  const tanks = new Map();
  for (const entry of entries) {
    const key = tankOf(entry);
    if (!tanks.has(key))
      tanks.set(key, { name: (entry.fuelSubType || "").trim(), entries: [] });
    tanks.get(key).entries.push(entry);
  }
  return [...tanks.values()].sort(
    (a, b) => b.entries.length - a.entries.length,
  );
}

// How far a full tank goes, from its capacity and the average consumption.
export function tankRange(vehicle, tankName, entries) {
  const capacity = (vehicle.tankCapacities || {})[
    vehicle.separateTanks ? tankOf({ fuelSubType: tankName }) : ""
  ];
  const total = (key) => entries.reduce((sum, entry) => sum + entry[key], 0);
  const [distance, fuel] = [total("distance"), total("fuel")];
  return capacity && distance && fuel ? (capacity * distance) / fuel : null;
}

// Average over all the distance driven, not the average of the single fillups.
export function averageMileage(entries, option) {
  const total = (key) => entries.reduce((sum, entry) => sum + entry[key], 0);
  const [distance, fuel] = [total("distance"), total("fuel")];
  if (!distance || !fuel) return null;
  return option === "litre_100km" ? (fuel / distance) * 100 : distance / fuel;
}

// Whether the distance since the last fillup is more than twice the usual one,
// so that a fillup was probably not recorded. `readings` are the odometer
// readings so far, in any order.
export function looksMissed(readings, odoReading) {
  const sorted = [...readings].sort((a, b) => a - b);
  if (sorted.length < 4) return false;
  const distances = sorted.slice(1).map((odo, i) => odo - sorted[i]);
  const usual = distances.sort((a, b) => a - b)[
    Math.floor(distances.length / 2)
  ];
  return usual > 0 && odoReading - Math.max(...readings) > usual * 2;
}
