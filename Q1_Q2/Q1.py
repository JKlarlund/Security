g = 42
p = 29837
pk = 22690

def mulInverse(x, p):
    return pow(x, -1, p)

def bruteForce(g, p, pk):
    l = []
    for x in range(p-2):
        if g**x % p == pk:
            return x
    return -1
x = bruteForce(g, p, pk)

c1, c2 = (23447, 8372)

c1Inverse = mulInverse(c1, p)

sID = (c1Inverse**x * c2) % p

print(sID)
