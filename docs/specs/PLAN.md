# printkit: Plan

1. **Geometry and profiles** (Phase 1). Lengths, paper sizes, profiles,
   page geometry in points and pixels, proofing guides.
2. **PDF output** (Phase 1). Raster pages with trim and bleed boxes.
3. **First release** (Phase 1). README, changelog, CI, `v0.1.0` tag once CI
   passes.
4. **Print-service output** (Phase 2). Crop marks, profiles for specific
   services from their published file requirements, and PDF/X output intent,
   driven by a real service integration rather than ahead of one.

Each step ships with unit tests. Later phases wait for a program that needs
them.
