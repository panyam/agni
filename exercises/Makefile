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

# Every exercise's name is phony, since a name can also be a folder here: datasheets/ holds the
# datasheets exercise's recipes, and platform-chart/ the chart exercise's files. Without this, make
# reads the folder as the target and reports it up to date. Make applies no pattern rule to a phony
# target, so the names get an explicit one.
EXERCISES := $(sort $(shell sed -n 's/^exercise-\([a-z0-9-]*\):.*/\1/p' exercises.mk))
.PHONY: $(EXERCISES)
$(EXERCISES):
	@$(MAKE) --no-print-directory -C .. exercise-$@

%:
	@$(MAKE) --no-print-directory -C .. exercise-$@
