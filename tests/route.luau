local Core=require("../studio/RouteCore")
local function test(mode)
    local pos,bag,coins,cycles,menus=0,0,200,0,0
    local used=if mode=="full" then 14 elseif mode=="partial" then 12 else 0
    local loaded=used
    local replans,blocked=0,false
    local w={}
    function w.check() if mode=="abort" and pos==3 then error("cancel",0) end end
    function w.home() return 1 end
    function w.npc() return 10 end
    function w.point(p) return p.X end
    function w.near(p) return pos==p end
    function w.detour() replans+=1 end
    function w.clear() end
    function w.pause(s) assert(s>=0) end
    function w.path(goal) if mode=="wall" then return nil end return {goal} end
    function w.walk(p)
        if p==3 and not blocked then blocked=true;return false end
        pos=p;return true
    end
    function w.scan()
        return {filled=loaded,capacity=14,section=if loaded<14 then 1 else nil,slot=loaded+1,
            bag=bag,coins=coins,price=5,used={loaded}}
    end
    function w.report(_,s,n) cycles=n end
    function w.buy(n)
        assert(pos==10 and bag==0 and n<=14-loaded)
        if mode=="empty" then return false end
        bag=n;coins-=5*n;return true
    end
    local visible=false
    function w.menu(s)
        if mode=="menu" then error("menu unavailable",0) end
        assert(pos==1)
        if not visible then menus+=1 end
        visible=true
    end
    function w.close() visible=false end
    function w.load(n,i)
        assert(pos==1 and visible and i==loaded+1 and bag>0)
        if mode~="stalled" then loaded+=1;bag-=1 end
        return true
    end
    local ok,err=pcall(Core.run,w,{Car=1,NPC=1,Batch=3,Delay=500,Points={{X=3},{X=7}}})
    if mode=="ok" or mode=="partial" or mode=="full" then
        assert(ok,err)
        assert(loaded==14 and bag==0 and coins==200-(14-used)*5)
        assert(cycles==math.ceil((14-used)/3) and menus==cycles and not visible)
        if mode=="ok" then assert(replans==1 and pos==1) end
    else
        assert(not ok and loaded==0 and cycles==0)
    end
    print("RouteCore",mode,"OK",loaded,cycles,coins)
end
for _,m in {"ok","partial","full","wall","empty","menu","stalled","abort"} do test(m) end
