from copy import deepcopy
class Solution:
    def checkInclusion(self, s1: str, s2: str) -> bool:
        a = {}
        b = {}
        idx = 0
        for s in s1:
            if b.get(s):
                b[s] += 1
            else:
                b[s] = 1
        # for char in s2:
        #     if b.get(char) > 0:
        #         b[char] -= 1
        #     else:
        #         continue
        for i in range (len(s2)-len(s1)+1):
            print(s2[i:i+len(s1)], i, i+len(s1),len(s2),len(s1))
            temp = deepcopy(b)
            for char in s2[i:i+len(s1)]:
                if int(temp.get(char, 0)) > 0:
                    temp[char] -= 1
                    if temp[char] == 0:
                        del temp[char]
                else:
                    break
            print(temp)
            if temp == {}: return True
            
        return False
                
