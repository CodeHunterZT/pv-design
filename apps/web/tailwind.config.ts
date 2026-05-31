import type { Config } from "tailwindcss";

const config: Config = {
  content: ["./src/**/*.{ts,tsx}"],
  theme: {
    extend: {
      colors: {
        surface: "#f7f9fb",
        ink: "#17202a",
      },
    },
  },
  plugins: [],
};

export default config;
