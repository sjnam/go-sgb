% This is a GWEB (Go) version of queen_wrap.ch, (c) 1993 Stanford University.
% It is not part of the Stanford GraphBase.
It's a demonstration "change file", which converts the demonstration program
called "queen" into a similar demonstration program called "queen_wrap".

Change files make it easy to modify GWEB source programs without
touching the master files, thereby remaining totally compatible with
all other users. Anybody can make whatever modifications they like
in change files, but everybody is supposed to leave the master files
intact. Please also leave the present file intact, so that it remains
as a useful demonstration of the change-file idea.

The format of change files is simple: First comes a line that begins with @x,
then comes a line that is a verbatim copy of some line from the master file,
followed by zero or more additional lines that should match the subsequent
lines of the master file. Then you say @y, and then you give replacement
lines for everything between @x and @y in the master file. Then you say @z.
All changes must occur in the order of replaced text in the master file,
and must be uniquely identifiable by the first line that follows @x.

(GWEB looks at changes after it has inserted the files that are mentioned in
lines that begin with @i; so you can change a line of an included file, but
you can't change the @i line itself.)

Optional comments may follow @x, @y, or @z on a line, and may occur outside
of @x-@y-@z groups. In fact, you are now reading such an optional comment.

@x change the program title, and replace the copyright notice by a change notice
\def\title{QUEEN}
@y
\def\title{QUEEN\_WRAP}
\let\maybe=\iffalse % tell GWEB to print only sections that change
\def\prerequisite#1{} \def\prerequisites#1#2{} % disable boilerplate macros
\def\botofcontents{\vskip 0pt plus 1filll \parskip=0pt
  This program was obtained by modifying {\sc QUEEN} in the \GO/ version
  of the Stanford GraphBase.\par   Only sections that have changed are listed here.\par}
@z

@x now we modify the introductory remarks of section 1
An ASCII file called \.{queen.gb} is also produced. Other programs
can obtain a copy of the queen graph by calling |gbsave.RestoreGraph("queen.gb")|.
You might find it interesting to compare the output of {\sc QUEEN} with
the contents of \.{queen.gb}; the former is intended to be readable
by human beings, the latter by computers.
@y
Unlike an ordinary chessboard, the board considered here ``wraps around''
at the left and right edges, so that it is essentially a cylinder.
It does not, however, wrap around at the top and bottom; double wrapping
would actually allow a lowly bishop to move from any given cell to any other,
in two different ways.

An ASCII file called \.{queen\_wrap.gb} is also produced. Other programs
can obtain a copy of the graph by calling |gbsave.RestoreGraph("queen_wrap.gb")|.
You might find it interesting to compare the output of {\sc QUEEN\_WRAP} with
the contents of \.{queen\_wrap.gb}; the former is intended to be readable
by human beings, the latter by computers.
@z

@x changes to the code of section 1
	g, err := gbbasic.Board(3, 4, 0, 0, -1, 0, false) // a graph with rook moves
	check(err)
	gg, err := gbbasic.Board(3, 4, 0, 0, -2, 0, false) // a graph with bishop moves
	check(err)
	ggg, err := gbbasic.Gunion(g, gg, false, false) // a graph with queen moves
	check(err)
	check(gbsave.SaveGraph(ggg, "queen.gb")) // generate an ASCII file for |ggg|
@y we add wraparound
	g, err := gbbasic.Board(3, 4, 0, 0, -1, 2, false) // a graph with rook moves and wrapping
		// we set |wrap=2| because only the second coordinate wraps
	check(err)
	gg, err := gbbasic.Board(3, 4, 0, 0, -2, 2, false) // a graph with bishop moves and wrapping
	check(err)
	ggg, err := gbbasic.Gunion(g, gg, false, false) // a graph with queen moves and wrapping
	check(err)
	check(gbsave.SaveGraph(ggg, "queen_wrap.gb")) // generate an ASCII file for |ggg|
@z

@x change to the code of section 2
fmt.Print("Queen Moves on a 3x4 Board\n\n")
@y
fmt.Print("Queen Moves on a Cylindrical 3x4 Board\n\n")
@z

A change file is usually much shorter than the master file, but the
present one is an exception because the master file itself is short.
You can use many different change files with the same master file.

To run the queen_wrap program on a UNIX system, you can say
  gtangle -o ../queen_wrap queen.gw queen_wrap.ch
and then compile and go:
  go run ../queen_wrap
(The .gw is optional in the first argument to gtangle; the .ch is optional
in the second. The output is always called queen.go, like the master file;
that's why we put it into a directory of its own. If you say "make queen_wrap"
at the root of the repository, all this is done for you.)

The Go compiler and debugger will refer to appropriate lines of the original
source file queen.gw and/or the change file queen_wrap.ch when you are
troubleshooting. You need never look at the file queen.go that was
output by gtangle, although the compiler and debugger will want to see it.

To obtain a TeXed documentation, you can say
  gweave -o ../queen_wrap queen.gw queen_wrap.ch
  cd ../queen_wrap
  luatex queen.tex
after which you print the file queen.pdf output by TeX.
