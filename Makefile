# Makefile for go-sgb.
#
#   make            # tangle everything, then go vet + go test
#   make tangle     # .gw -> .go (and _test.go) for the library packages
#   make doc        # typeset a .pdf of every web, with gweave
#   make twill      # typeset book-style .pdf files with gtwill, with a mini-index
#                   #   on every right-hand page
#   make test       # go vet + go test
#   make clean      # remove generated files (but not the .go of the packages)
#
# The .go files of the library packages are committed, so that `go get' works
# (although the .gw files are the primary artifacts). The .go files of the demos
# and of the installation test in the root directory are not committed.

GTANGLE ?= gtangle
GWEAVE  ?= gweave
GTWILL  ?= gtwill
REFSORT ?= gtwill-refsort
LUATEX  ?= luatex
# every line of a .log file that matches this pattern is a defect
WARNS   := '^! \|Overfull\|Underfull\|Error\|Missing\|Undefined'

PKGS  := gbflip gbio gbgraph gbsort gbwords gbdijk gbmiles gbsave gbbasic gbbooks gbgames gbrand gbroget gblisa gbecon gbplane gbgates gbraman
DEMOS := demos/word_components demos/ladders demos/miles_span demos/queen demos/book_components demos/football demos/chain_bound demos/roget_components demos/assign_lisa demos/econ_order demos/take_risc demos/multiply demos/girth
# The installation test is not a demo; it stays in the root directory, as in the original.
ROOTS := test_sample

.PHONY: all tangle doc twill test clean queen_wrap $(PKGS) $(DEMOS) $(ROOTS)
.DEFAULT_GOAL := all

all: tangle $(DEMOS) $(ROOTS) queen_wrap test

tangle: $(PKGS)

$(PKGS) $(DEMOS):
	cd $@ && $(GTANGLE) $(notdir $@).gw

$(ROOTS):
	$(GTANGLE) $@.gw

# There is no web called queen_wrap.gw: The program comes from queen.gw and the
# change file queen_wrap.ch. The output is called queen.go too, so it goes into
# another directory, where it does not clash with the program it was made from.
queen_wrap:
	mkdir -p demos/queen_wrap
	cd demos/queen && $(GTANGLE) -o ../queen_wrap queen.gw queen_wrap.ch

test:
	go vet ./...
	go test ./...

# gweave and gtwill ask the Go type checker about the .go files beside a web, so that
# types come out in bold and imported constants in typewriter; and when there are no
# .go files, they skip this step without a word. The .go files of the demos are not
# committed; so we tangle everything before we typeset anything.
doc twill: tangle $(DEMOS) $(ROOTS)

# In nonstopmode, luatex does not wait after an error; it puts everything into the .log.
doc:
	for p in $(PKGS) $(DEMOS); do \
	  (cd $$p && $(GWEAVE) -gotypes $$(basename $$p).gw && \
	   luatex --interaction=nonstopmode $$(basename $$p).tex); \
	done
	for r in $(ROOTS); do \
	  $(GWEAVE) -gotypes $$r.gw && luatex --interaction=nonstopmode $$r.tex; \
	done
	mkdir -p demos/queen_wrap
	cd demos/queen && $(GWEAVE) -gotypes -o ../queen_wrap queen.gw queen_wrap.ch
	cd demos/queen_wrap && luatex --interaction=nonstopmode queen.tex

# The original SGB book was typeset with CTWILL, and gtwill is its counterpart for
# GWEB: It writes the .tex and .aux files; the first run of TeX puts the entries of
# the mini-indexes into the .mref file; gtwill-refsort sorts them into the .smref
# file; and the second run of TeX reads that file and makes the mini-indexes.
# An old .smref refers to pages that might not exist any more, so we delete it
# before the first run. The names of the output files are the same as with gweave
# (foo.tex, foo.pdf); hence `make doc' and `make twill' overwrite each other's results.
#
# These commands are executed in the web's own directory, when the shell variable j
# holds its name. If luatex dies of a fatal error, the log might say only `error'
# in lowercase letters, which WARNS does not catch; so we also see if a PDF was made.
TWILL_TEX = rm -f $$j.smref; \
	  $(LUATEX) --interaction=nonstopmode $$j.tex >/dev/null; \
	  $(REFSORT) < $$j.mref > $$j.smref && \
	  $(LUATEX) --interaction=nonstopmode $$j.tex >/dev/null; \
	  if [ -s $$j.pdf ]; then echo "$$j.pdf: `grep -ac $(WARNS) $$j.log` warnings"; \
	  else echo "$$j.pdf: NOT PRODUCED (see $$j.log)"; fi

# We leave chain_bound out, because its PDF, which is committed, was made with gweave.
TWILL_DEMOS := $(filter-out demos/chain_bound,$(DEMOS))

# Before gtwill processes a web, twill/bux.py writes two files into the web's
# directory: system.bux (the names of the packages that it imports) and, if the web
# is called foo, foo.bux (the hints from twill/hints.txt). The comments in those two
# files of twill/ explain how they work. Some hints borrow from the .aux file of
# another web, which might come later in the list; so first we run gtwill once on
# every web, to make all of the .aux files. The shell variable j is the web's name.
BUX = python3 $(CURDIR)/twill/bux.py

twill:
	@for p in $(PKGS) $(TWILL_DEMOS); do \
	  (cd $$p && $(GTWILL) -gotypes $$(basename $$p).gw >/dev/null 2>&1); \
	done; \
	for j in $(ROOTS); do $(GTWILL) -gotypes $$j.gw >/dev/null 2>&1; done
	for p in $(PKGS) $(TWILL_DEMOS); do \
	  (cd $$p && j=$$(basename $$p) && $(BUX) $$j $$j.gw && \
	   $(GTWILL) -gotypes $$j.gw && { $(TWILL_TEX); }); \
	done
	for j in $(ROOTS); do \
	  $(BUX) $$j $$j.gw && $(GTWILL) -gotypes $$j.gw && { $(TWILL_TEX); }; \
	done
	mkdir -p demos/queen_wrap
	cd demos/queen && $(BUX) queen queen.gw queen_wrap.ch && \
	  $(GTWILL) -gotypes -o ../queen_wrap queen.gw queen_wrap.ch
	cd demos/queen_wrap && j=queen && { $(TWILL_TEX); }

clean:
	rm -f */*.tex */*.idx */*.scn */*.toc */*.log */*.pdf */*.dvi
	rm -f demos/*/*.go demos/*/*.tex demos/*/*.idx demos/*/*.scn demos/*/*.toc demos/*/*.log demos/*/*.dvi
	rm -f */*.aux */*.mref */*.smref demos/*/*.aux demos/*/*.mref demos/*/*.smref  # made by gtwill
	rm -f */*.bux demos/*/*.bux *.bux    # made by twill/bux.py
	# chain_bound.pdf and decoframe.pdf are committed (.gitignore makes exceptions
	# for them), so they stay; the PDFs of all other demos can be made again.
	find demos -mindepth 2 -maxdepth 2 -name '*.pdf' \
	  ! -name chain_bound.pdf ! -name decoframe.pdf -delete
	rm -f demos/*/*.mpx demos/*/*.[0-9]*        # made by MetaPost (but the *.mp files stay)
	for r in $(ROOTS); do \
	  rm -f $$r.go $$r.tex $$r.idx $$r.scn $$r.toc $$r.log $$r.pdf $$r.aux $$r.mref $$r.smref; \
	done
