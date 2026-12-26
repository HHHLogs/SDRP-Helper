-- Execute packaged scripts under a deterministic clock. The adapter substitutes
-- Studio services, physics and rendering, not the server, shop, UI or route logic.
local now,jobs=0,{}
local os={clock=function() return now end}
local task={}
function task.wait(seconds) return coroutine.yield(seconds) end
function task.spawn(fn)
    local thread=coroutine.create(fn)
    table.insert(jobs,{thread=thread,at=now})
end
local function advance(duration)
    local untilTime=now+duration
    while true do
        local first,index=math.huge,nil
        for i,job in ipairs(jobs) do if job.at<first then first,index=job.at,i end end
        if first>untilTime then now=untilTime;return end
        local job=table.remove(jobs,index)
        now=first
        local ok,d=coroutine.resume(job.thread,job.delay)
        assert(ok,d)
        if coroutine.status(job.thread)~="dead" then
            job.at=now+d;job.delay=d;table.insert(jobs,job)
        end
    end
end
local function signal()
    local listeners={}
    return {
        Connect=function(self,f) table.insert(listeners,f);return {Disconnect=function() table.clear(listeners) end} end,
        Wait=function() task.wait(0.016) end,
        emit=function(self,...)
            local args=table.pack(...)
            for _,f in ipairs(listeners) do task.spawn(function() f(table.unpack(args,1,args.n)) end) end
        end
    }
end
local Vector3={}
local metatable={__sub=function(a,b) return Vector3.new(a.X-b.X,a.Y-b.Y,a.Z-b.Z) end}
function Vector3.new(x,y,z) return setmetatable({X=x,Y=y,Z=z},metatable) end
local Vector2={new=function(x,y)return {Magnitude=math.sqrt(x*x+y*y)}end}
local UDim2={fromScale=Vector2.new,fromOffset=Vector2.new}
local Color3={fromRGB=Vector3.new,new=Vector3.new}
local Enum=setmetatable({},{__index=function() return setmetatable({},{__index=function(_,k)return k end}) end})
local warn=print
local workspace={}
local player,remote,panel
local purchases={}
local instances={}
local Instance={}
local methods={}
function Instance.new(kind,parent)
    local v=setmetatable({ClassName=kind,Parent=parent,Visible=true,Enabled=true,attributes={},
        Value=if kind=="StringValue" then "" else 0},
        {__index=function(self,k)
            if k=="CFrame" then return self.Position end
            return methods[k]
        end})
    if kind=="RemoteEvent" then remote=v;v.OnClientEvent=signal();v.OnServerEvent=signal() end
    if kind=="Frame" then panel=v end
    table.insert(instances,v)
    return v
end
function methods:IsDescendantOf(obj)
    local p=self.Parent
    while p do if p==obj then return true end;p=p.Parent end
    return false
end
function methods:SetAttribute(k,v)
    if k=="Lamps" and v>(self.attributes[k] or 0) then table.insert(purchases,v) end
    self.attributes[k]=v
end
function methods:GetAttribute(k) return self.attributes[k] end
function methods:WaitForChild(k) return self[k] or remote end
function methods:FindFirstChild(k) return self[k] end
function methods:FindFirstChildOfClass(k) return self[k] end
function methods:SetNetworkOwner() end
function methods:SetNetworkOwnershipAuto() end
function methods:FireServer(...) self.OnServerEvent:emit(player,...) end
local menus,open=0,false
function methods:FireClient(p,serial,s)
    if serial>0 and not open then menus+=1 end
    open=serial>0
    self.OnClientEvent:emit(serial,s)
end
player=Instance.new("Player",{})
player.PlayerGui=Instance.new("PlayerGui",player)
player.PlayerScripts=Instance.new("PlayerScripts",player)
player.PlayerScripts.PlayerModule={GetControls=function()return {Enable=function() end,Disable=function()end} end}
local char=Instance.new("Character",workspace)
player.Character=char
local root=Instance.new("Root",char)
local human=Instance.new("Humanoid",char)
char.HumanoidRootPart,char.Humanoid=root,human
human.Health=100
root.Position=Vector3.new(-51,3,0)
local input={WindowFocusReleased=signal(),WindowFocused=signal(),InputBegan=signal()}
local game={Players={LocalPlayer=player,GetPlayers=function()return {player}end},
    RunService={IsStudio=function()return true end,RenderStepped=signal()},
    HttpService={GenerateGUID=function()return "testsession" end},
    ReplicatedStorage=Instance.new("ReplicatedStorage"),UserInputService=input,PathfindingService={}}
function game:GetService(k) return assert(self[k]) end
local function require(v) return assert(v) end
local core=(function()
-- INSERT RouteCore
end)()
local map=(function()
-- INSERT RouteMap
end)()
local script={Parent={RouteCore=core,RouteMap=map}}
local car=map.cars[1]
local parked={}
for _,o in ipairs(instances) do
    if o.ClassName=="Part" and o.Parent==car.body.Parent then
        assert(o.Anchored);parked[o]=o.Position
    end
end
-- Grid search across the actual map's container footprints. No Studio navmesh.
local blocked={}
local function cell(x,z)return (x+100)*256+z+100 end
for _,o in ipairs(instances) do
    if o.Name=="Block" and o.CanCollide then
        for x=-53,54 do for z=-44,44 do
            if math.abs(x-o.Position.X)<o.Size.X/2+2 and math.abs(z-o.Position.Z)<o.Size.Z/2+2 then
                blocked[cell(x,z)]=true
            end
        end end
    end
end
local walks=0
function human:MoveTo(pt)
    assert(not blocked[cell(pt.X,pt.Z)])
    root.Position=Vector3.new(pt.X,3,pt.Z)
    walks+=1
end
function game.PathfindingService:CreatePath()
    local path={Blocked=signal()}
    function path:ComputeAsync(start,goal)
        local a,b=cell(start.X,start.Z),cell(goal.X,goal.Z)
        local queue,prev={a},{[a]=a}
        local i=1
        while not prev[b] and i<=#queue do
            local p=queue[i];i+=1
            for _,d in {256,-256,1,-1} do
                local v=p+d
                if not prev[v] and not blocked[v] and math.abs(v%256-100)<=44 and math.abs(v//256-100)<=54 then
                    prev[v]=p;table.insert(queue,v)
                end
            end
        end
        assert(prev[b])
        local result={}
        while a~=b do
            table.insert(result,1,{Position=Vector3.new(b//256-100,0,b%256-100)})
            b=prev[b]
        end
        self.points=result;self.Status="Success"
    end
    function path:GetWaypoints()return self.points end
    return path
end
task.spawn(function()
-- INSERT RouteServer
end)
task.spawn(function()
-- INSERT RouteClient
end)
local function key()input.InputBegan:emit({KeyCode="K"},false);advance(0.05)end
local function filled()
    local count=0
    for _,slots in ipairs(car.slots) do
        for _,slot in ipairs(slots) do if slot.Value=="Lamp" then count+=1 end end
    end
    return count
end
advance(1)
if testCase=="hidden" then
    key()
    advance(1)
    assert(panel.Visible and filled()==0)
    panel.Visible=false
    advance(3)
    assert(not player:GetAttribute("AutoMoving") and filled()==0 and player:GetAttribute("Lamps")==3)
    print("Hidden loading panel stops before first slot OK")
    return
end
if testCase=="holes" then
    for n,section in ipairs(car.slots) do
        for i,slot in ipairs(section) do
            if not ((n==1 and i==4) or (n==5 and i==1)) then slot.Value="Existing" end
        end
    end
    key()
    advance(8)
    assert(filled()==2 and #purchases==1 and purchases[1]==2 and player:GetAttribute("Coins")==190)
    assert(car.slots[1][4].Value=="Lamp" and car.slots[5][1].Value=="Lamp")
    assert(menus==1 and not panel.Visible and not player:GetAttribute("AutoMoving"))
    print("Two nonadjacent free slots filled without replacing occupied slots OK")
    return
end
key()
advance(0.48)
assert(player:GetAttribute("Lamps")==3 and filled()==0)
key()
advance(2)
assert(not player:GetAttribute("AutoMoving") and player:GetAttribute("Lamps")==3 and filled()==0)
key()
advance(40)
assert(filled()==14,player:GetAttribute("RouteStage"))
assert(player:GetAttribute("Coins")==130 and player:GetAttribute("Lamps")==0)
assert(map.npcs[1].stock.Value==86 and map.npcs[2].stock.Value==100)
assert(table.concat(purchases,",")=="3,3,3,3,2")
assert(not panel.Visible and menus==5 and not player:GetAttribute("AutoMoving"))
for part,pos in pairs(parked) do assert(part.Anchored and part.Position==pos) end
local before=walks
key();advance(2)
assert(filled()==14 and player:GetAttribute("Coins")==130 and walks==before+1)
print("RBXLX Luau harness (Studio services simulated): K stop/resume; purchases",table.concat(purchases,","),"menus",menus,"filled",filled(),"stationary car OK")
