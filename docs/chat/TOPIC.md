assess the architectural complexity costs of maintaining the URI and web form compatability in this project. compare that with moving bikegeo to an
  API oriented architecture. consider this in the context of the new query work. consider this with the idea that the web interface will likely only
  want to grow in capabilities, so a HTML 1.0 focus might not scale. consider that I might be OK with something like a react based app, since those are
  so ubiquitous now the maintenance costs are manageable.

I am primarily interested in architectural cleanliness, reductions in accidental complexity, architectural maleability, avoiding wasted work.

I'd love to eventually make the web UI a richer experience. The current form based stuff is klunky.

I find cramming requests into URI args in the current design to be klunky and conceptually odd.

I would love an option that allows for a seamless port of the core back to Rust...still waiting to find a reason to scratch that itch.
