my %button = (Click => 0, RightClick => 2, CtrlClick => 16, Hover => 35, Scroll => 65, ScrollUp => 64);
s{^(Click|RightClick|CtrlClick|Hover|Scroll|ScrollUp) (\d+) (\d+)(?: (\d+))?$}{
  my ($b, $x, $y, $n) = ($button{$1}, $2, $3, $4 || 1);
  my $press = "\e[<$b;$x;${y}M";
  my $events = $b >= 32 ? $press x $n : "$press\e[<$b;$x;${y}m";
  qq{Type\@0ms "$events"}
}e;
