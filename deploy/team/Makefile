# A team's install on this machine (agni issue 2467). The root Makefile runs each target here as
# make team-<target>, such as make team-up. deploy/team/README.md is the guide, and team.sh's
# header lists the targets. Every variable it reads passes through: AGNI_VERSION, TEAM_DATA,
# TEAM_PORT, TEAM_CLUSTER, SAMPLES_DIR, and ONE for seed.
ROOT := $(abspath ../..)

.PHONY: up down delete reset status seed reload watch ca

up down delete reset status reload watch ca:
	./team.sh $@

# seed pushes with the checkout's own CLI, so a stale agni on the PATH can't change what it sends.
seed:
	$(MAKE) -C $(ROOT) agni
	AGNI=$(ROOT)/bin/agni ./team.sh seed
