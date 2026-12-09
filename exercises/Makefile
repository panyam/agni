# Runs an exercise by its short name (agni issue 2284): `make -C exercises viewer-review` runs
# `make exercise-viewer-review` from the repo root, with any VAR=value passed along. The rules live in
# exercises.mk, which the top-level Makefile includes. `make -C exercises` lists the names.

.DEFAULT_GOAL := list

.PHONY: list
list:
	@sed -n 's/^exercise-\([a-z0-9-]*\):.*/\1/p' exercises.mk | sort -u

# Make tries to remake its makefiles before anything else. These rules keep the catch-all below from
# sending them to the root as exercises.
Makefile exercises.mk: ;

%:
	@$(MAKE) --no-print-directory -C .. exercise-$@
