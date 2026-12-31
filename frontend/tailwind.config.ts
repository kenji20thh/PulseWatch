import type { Config } from "tailwindcss";

export default {
  content: ["./src/**/*.{ts,tsx}"],
  theme: {
    extend: {
      colors: {
        bg: "#09111F", card: "#101A2C", line: "#213049", muted: "#93A4C0",
        accent: { DEFAULT: "#4573E8", hover: "#3862D0" },
        ok: "#3DDC97", warn: "#F5B942", bad: "#FF6B6B",
      },
      fontFamily: { sans: ["var(--font-sans)", "system-ui", "sans-serif"] },
    },
  },
} satisfies Config;
