g = 42
p = 29837
pk = 22690

c1, c2 = (23447, 8372)
snoopedMessage = 26000

def alterSnoopedMessage(snoopedMessage, modifiedMessage, c2):
    frac = snoopedMessage/modifiedMessage
    return c2*1/frac

#Assuming my student ID is 25000, don't know what it actually is - but would be the same :D
alteredMessage = alterSnoopedMessage(snoopedMessage, 25000, c2)

print("original message " + str(c1) + ", " + str(c2))
print("modified message " + str(c1) + ", " + str(alteredMessage))

