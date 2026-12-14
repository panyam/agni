# A team's install on this machine (agni issue 2467). The root Makefile runs each target here as
# make team-<target>, such as make team-up. deploy/team/README.md is the guide, and team.sh's
# header lists the targets. Every variable it reads passes through: AGNI_VERSION, TEAM_DATA,
# TEAM_PORT, TEAM_CLUSTER, TEAM_BLOBS, SAMPLES_DIR, and ONE for seed. ds-up, ds-down and ds-reset run the
# datasheet side as a release of its own beside agni (agni issue 2502).
ROOT := $(abspath ../..)

.PHONY: help up down delete reset status seed reload watch ca ds-up ds-down ds-reset

# help lists the targets as make team-<target>, from team.sh's header, which stays their one list.
help:
	@echo "A team's install on this machine. Run each target from the repo root:"
	@echo
	@sed -n -e 's/^#   team\.sh \([a-z-]*\)/  make team-\1  /p' -e 's/^#                     /                        /p' team.sh
	@echo
	@echo "The guide: https://panyam.github.io/agni/build/team-install/"

up down delete reset status reload watch ca ds-up ds-down ds-reset:
	./team.sh $@

# seed pushes with the checkout's own CLI, so a stale agni on the PATH can't change what it sends,
# and reads the datasheet corpus's listing with the checkout's own agnids.
seed:
	$(MAKE) -C $(ROOT) agni agnids
	AGNI=$(ROOT)/bin/agni AGNIDS=$(ROOT)/bin/agnids ./team.sh seed
