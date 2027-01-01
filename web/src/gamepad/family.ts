// Which kind of controller a Gamepad.id names, to draw its buttons.
export type Family = 'xbox' | 'playstation' | 'nintendo'

/** Brand names, the same in every language. */
export const FAMILIES: Record<Family, string> = { xbox: 'Xbox', playstation: 'PlayStation', nintendo: 'Nintendo' }

const VENDORS: Record<string, Family> = { '045e': 'xbox', '054c': 'playstation', '057e': 'nintendo' }

// Chromium: "… (STANDARD GAMEPAD Vendor: 054c Product: 0ce6)"; Firefox: "054c-0ce6-…".
const vendorOf = (id: string) => /vendor: ([0-9a-f]{4})/.exec(id)?.[1] ?? /^([0-9a-f]{4})-[0-9a-f]{4}-/.exec(id)?.[1]

export function familyOf(id: string): Family {
  const name = id.toLowerCase()
  // A wrapper such as Steam Input presents any pad as XInput.
  if (name.includes('xinput') || name.includes('xbox')) return 'xbox'
  const vendor = VENDORS[vendorOf(name) ?? '']
  if (vendor) return vendor
  // A DualShock 4 calls itself just "Wireless Controller"; many others only end so.
  if (/dualsense|dualshock|playstation|\bps[345]\b|^wireless controller/.test(name)) return 'playstation'
  if (/nintendo|switch|pro controller|joy-?con/.test(name)) return 'nintendo'
  return 'xbox' // also the ROG Ally and other PC pads
}
