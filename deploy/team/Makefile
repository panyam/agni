# A team's install on this machine (agni issue 2467). The root Makefile runs each target here as
# make team-<target>, such as make team-up. deploy/team/README.md is the guide, and team.sh's
# header lists the targets. Every variable it reads passes through: AGNI_VERSION, TEAM_DATA,
# TEAM_PORT, TEAM_CLUSTER, SAMPLES_DIR, and ONE for seed. ds-up, ds-down and ds-reset run the
# datasheet side as a release of its own beside agni (agni issue 2502).
ROOT := $(abspath ../..)

.PHONY: up down delete reset status seed reload watch ca ds-up ds-down ds-reset

up down delete reset status reload watch ca ds-up ds-down ds-reset:
	./team.sh $@

# seed pushes with the checkout's own CLI, so a stale agni on the PATH can't change what it sends,
# and reads the datasheet corpus's listing with the checkout's own agnids.
seed:
	$(MAKE) -C $(ROOT) agni agnids
	AGNI=$(ROOT)/bin/agni AGNIDS=$(ROOT)/bin/agnids ./team.sh seed
