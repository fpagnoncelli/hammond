export const mileageUnits = {
  litre_100km: 'L/100km',
  km_litre: 'km/L',
  mpg: 'mpg US',
  mpg_uk: 'mpg UK',
}

// Average over all the distance driven, not the average of the single fillups.
export function averageMileage(entries, option) {
  const total = (key) => entries.reduce((sum, entry) => sum + entry[key], 0)
  const [distance, fuel] = [total('distance'), total('fuel')]
  if (!distance || !fuel) return null
  return option === 'litre_100km' ? (fuel / distance) * 100 : distance / fuel
}
