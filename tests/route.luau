local Core = require("../studio/RouteCore")
local function exercise(mode)
    local blocked,carried,stored,replans=false,false,0,0
    local pos=0
    local progress=0
    local actions={}
    local world={
        point=function(p) return p.X end,home=function() return 1 end,npc=function() return 10 end,
        check=function() if mode=="abort" and pos==3 then error("cancel",0) end end,
        pause=function(sec) assert(sec>=0) end,
        near=function(goal) return pos==goal end,
        path=function(goal) if mode=="wall" then return nil end return {goal} end,
        walk=function(p)
            if p==3 and not blocked then blocked=true;return false end
            pos=p;table.insert(actions,p);return true
        end,
        clear=function() end,detour=function() replans+=1 end,
        report=function(_,v,cycles) assert(v>=progress and cycles<=stored);progress=v end,
        take=function() assert(pos==10 and not carried);carried=true;return mode~="npc" end,
        carrying=function() return carried end,stored=function() return stored end,
        store=function() assert(pos==1 and carried);carried=false;if mode~="full" then stored+=1 end;return true end
    }
    local ok,err=pcall(Core.run,world,{Car=1,NPC=2,Loops=3,Delay=150,Points={{X=3},{X=7}}})
    if mode=="ok" then
        assert(ok,err);assert(stored==3 and pos==1 and progress==100 and replans==1)
        assert(table.concat(actions,",")=="1,3,7,10,7,3,1,3,7,10,7,3,1,3,7,10,7,3,1")
    else
        assert(not ok and stored==0 and progress<100)
        if mode=="wall" then assert(replans==3) end
    end
    print("RouteCore",mode,"OK",stored,replans)
end
for _,mode in {"ok","wall","npc","full","abort"} do exercise(mode) end
