import type { Config } from "tailwindcss";

const config: Config = {
  content: ["./src/**/*.{ts,tsx}"],
  theme: {
    extend: {
      colors: {
        bg: "#0B0D12",
        card: "#141820",
        line: "#232937",
        muted: "#8B93A7",
        accent: { DEFAULT: "#6366F1", hover: "#7578F5" },
        ok: "#22C55E",
        warn: "#F59E0B",
        bad: "#EF4444",
      },
      fontFamily: { sans: ["var(--font-sans)", "system-ui", "sans-serif"] },
    },
  },
  plugins: [],
};
export default config;
