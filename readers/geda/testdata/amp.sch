v 20200319 2
C 0 900 1 0 0 port_in.sym
{
T 0 1200 5 10 1 1 0 0 1
refdes=IN
}
C 1000 900 1 0 0 hres.sym
{
T 1200 1200 5 10 1 1 0 0 1
refdes=R1
}
C 2200 900 1 0 0 hres.sym
{
T 2400 1200 5 10 1 1 0 0 1
refdes=R2
}
C 3400 900 1 0 0 port_out.sym
{
T 3400 1200 5 10 1 1 0 0 1
refdes=OUT
}
N 600 1000 1000 1000 4
N 1800 1000 2200 1000 4
{
T 1900 1050 5 10 1 1 0 0 1
netname=N1
}
N 3000 1000 3400 1000 4
