# Public assets

This directory is intentionally lightweight for the hackathon build. Keeping it in the repository also makes the production Next.js Docker image deterministic because the Dockerfile copies `/app/public` into the runtime stage.

Add static logos, icons, or locally licensed assets here if needed. Sensitive case or sighting media must **never** be placed here; those uploads are handled by the private Go media store.
