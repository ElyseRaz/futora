/** @type {import('tailwindcss').Config} */
export default {
  content: ["./index.html", "./src/**/*.{ts,tsx}"],
  theme: {
    extend: {
      colors: {
        ink: "#14233b",
        paper: "#f6f8f6",
        pitch: "#e7f3ea",
        leaf: "#166534",
        muted: "#536157",
        line: "#dce3dd",
        control: "#7b887f",
      },
      fontFamily: {
        sans: ["DM Sans", "ui-sans-serif", "system-ui", "sans-serif"],
      },
      boxShadow: {
        soft: "0 1px 3px rgba(20, 35, 59, 0.06)",
      },
    },
  },
  plugins: [],
};
