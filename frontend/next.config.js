/** @type {import('next').NextConfig} */
const nextConfig = {
  experimental: {
    // This allows requests from your local network to the Next.js dev server.
    allowedDevOrigins: ["http://192.168.25.142:3000"],
  },
};

module.exports = nextConfig;
