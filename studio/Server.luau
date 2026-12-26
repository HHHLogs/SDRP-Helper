local Run=game:GetService("RunService")
if not Run:IsStudio() then return end
local Players=game:GetService("Players")
local Http=game:GetService("HttpService")
local Paths=game:GetService("PathfindingService")
local Core=require(script.Parent.RouteCore)
local Map=require(script.Parent.RouteMap)
local key="__LOCAL_KEY__"
local event=Instance.new("RemoteEvent")
event:SetAttribute("Standalone",key=="")
event.Name,event.Parent="RouteHeartbeat",game.ReplicatedStorage
local session=Http:GenerateGUID(false)
local actor,lastUI,lastContact=nil,-100,-100
local current=nil
local report={Session=session,ID=0,Stage="Ожидание",Cycles=0,Percent=0}
local function stage(text)
    report.Stage=text
    if actor then actor:SetAttribute("RouteStage","SD  /  "..text.."  ·  "..report.Percent.."%") end
end
local function release(job)
    if job.connection then job.connection:Disconnect();job.connection=nil end
    if job.human.Parent then job.human:MoveTo(job.root.Position) end
    if job.root.Parent then pcall(function() job.root:SetNetworkOwnershipAuto() end) end
    job.player:SetAttribute("AutoMoving",false)
    if job.parcel and job.parcel.Parent==job.character then job.parcel:Destroy() end
end
local function finish(job,err)
    if current~=job then return end
    current=nil
    release(job)
    report.Done=err==nil
    report.Error=err
    stage(err or "Маршрут завершён")
end
local function ready()
    return actor and actor.Parent and #Players:GetPlayers()==1 and os.clock()-lastUI<1.6 and actor.Character and
        actor.Character:FindFirstChild("HumanoidRootPart") and actor.Character:FindFirstChildOfClass("Humanoid")~=nil
end
event.OnServerEvent:Connect(function(player,ok)
    if actor and actor.Parent and actor~=player then return end
    actor=player
    lastUI=ok==true and os.clock() or -100
    if not ok and current then finish(current,"Интерфейс или фокус потерян") end
end)
local function guard(job)
    if current~=job then return "Остановлено" end
    if not ready() or actor.Character~=job.character or job.human.Health<=0 or not job.root.Parent then return "Игрок недоступен" end
    if os.clock()-lastContact>2.5 then return "Нет связи с Helper" end
    if os.clock()>job.deadline then return "Время истекло" end
end
-- Check the lease independently of yielding HTTP and path calculations.
task.spawn(function()
    while task.wait(0.1) do
        if current then
            local err=guard(current)
            if err then finish(current,err) end
        end
    end
end)
local function run(job,c)
    local root,human=job.root,job.human
    local w={}
    function w.check()
        local err=guard(job)
        if err then error(err,0) end
    end
    function w.near(goal)
        local d=root.Position-goal
        return Vector2.new(d.X,d.Z).Magnitude<2.8 and math.abs(d.Y)<5
    end
    function w.home(i) return Map.cars[i].pad.Position end
    function w.npc(i) return Map.npcs[i].pad.Position end
    function w.point(pt) return Vector3.new(pt.X,0.1,pt.Z) end
    function w.pause(seconds)
        local untilTime=os.clock()+seconds
        repeat w.check();task.wait(0.05) until os.clock()>=untilTime
    end
    function w.report(text,pct,cycles)
        report.Percent,report.Cycles=pct,cycles
        stage(text)
    end
    function w.detour() stage("Перестраиваю путь") end
    function w.clear()
        if job.connection then job.connection:Disconnect();job.connection=nil end
    end
    function w.path(goal)
        local path=Paths:CreatePath({AgentRadius=2,AgentHeight=5,AgentCanJump=true,WaypointSpacing=5})
        local ok=pcall(function() path:ComputeAsync(root.Position,goal) end)
        w.check()
        if not ok or path.Status~=Enum.PathStatus.Success then return nil end
        job.blocked=math.huge
        job.connection=path.Blocked:Connect(function(i)
            if i>=(job.index or 1) then job.blocked=math.min(job.blocked,i) end
        end)
        job.index=1
        return path:GetWaypoints()
    end
    function w.walk(point,i)
        job.index=i
        if point.Action==Enum.PathWaypointAction.Jump then human.Jump=true end
        if w.near(point.Position) then return true end
        human:MoveTo(point.Position)
        local timeout=os.clock()+3.5
        while not w.near(point.Position) do
            w.check()
            if i>=job.blocked or os.clock()>timeout then
                human:MoveTo(root.Position)
                return false
            end
            task.wait(0.05)
        end
        return true
    end
    function w.carrying() return job.parcel~=nil and job.parcel.Parent==job.character end
    function w.take(i)
        local npc=Map.npcs[i]
        if not npc.body:IsDescendantOf(workspace) or not w.near(w.npc(i)) or w.carrying() then return false end
        local parcel=Instance.new("Part")
        parcel.Name,parcel.Size,parcel.Color="Parcel",Vector3.new(1.6,1.4,1.6),Color3.fromRGB(249,158,43)
        parcel.CanCollide,parcel.Massless=false,true
        parcel.CFrame=root.CFrame*CFrame.new(0,0,-1.8)
        local weld=Instance.new("WeldConstraint")
        weld.Part0,weld.Part1,weld.Parent=root,parcel,parcel
        parcel.Parent=job.character
        job.parcel=parcel
        return w.carrying()
    end
    function w.stored(i) return #Map.cars[i].locker:GetChildren() end
    function w.store(i)
        local car=Map.cars[i]
        if not w.near(w.home(i)) or not w.carrying() or not car.locker:IsDescendantOf(workspace) then return false end
        local parcel=job.parcel
        parcel.WeldConstraint:Destroy()
        parcel.Anchored=true
        local index=w.stored(i)
        parcel.CFrame=car.pad.CFrame*CFrame.new(-6.2,4+math.floor(index/3)*1.45,(index%3-1)*1.7)
        parcel.Parent=car.locker
        job.parcel=nil
        car.label.Text="Авто "..i.."  ·  "..w.stored(i)
        return parcel.Parent==car.locker
    end
    root:SetNetworkOwner(nil)
    Core.run(w,c)
end
local function respond(c)
    if c.Mode=="idle" then
        if current then finish(current,"Остановлено") end
        report.ID=0
        return
    end
    if report.ID==c.ID or not ready() then return end
    if current then finish(current,"Смена маршрута") end
    local character=actor.Character
    local job={player=actor,character=character,human=character:FindFirstChildOfClass("Humanoid"),
        root=character.HumanoidRootPart,deadline=os.clock()+c.Limit}
    current=job
    report={Session=session,ID=c.ID,Cycles=0,Percent=0}
    if c.Mode=="record" then stage("Запись маршрута");return end
    actor:SetAttribute("AutoMoving",true)
    task.spawn(function()
        local ok,err=pcall(run,job,c)
        if ok then finish(job,nil) else
            warn(err)
            finish(job,if #tostring(err)<120 then tostring(err) else "Ошибка навигации")
        end
    end)
end
if key=="" then
    -- Public sample place has no private connection to the Windows app.
    local n=0
    event.OnServerEvent:Connect(function(player,ok,command)
        if player~=actor or not ok or command~="toggle" then return end
        if current then finish(current,"Остановлено");return end
        if not ready() then return end
        n+=1
        lastContact=os.clock()
        respond({Mode="play",ID=n,Car=1,NPC=1,Delay=400,Limit=180,Loops=1})
    end)
    while task.wait(0.35) do
        lastContact=os.clock()
        if actor and report.ID==0 then stage("K · Запуск или остановка") end
    end
end
while task.wait(0.35) do
    if actor then
        report.Ready=not not ready()
        if report.Ready then
            local pos=actor.Character.HumanoidRootPart.Position
            report.Position={X=pos.X,Z=pos.Z}
        end
        local ok,c=pcall(function()
            local r=Http:RequestAsync({Url="http://127.0.0.1:38971/route",Method="POST",
                Headers={["Content-Type"]="application/json",["X-SDRP"]=key},Body=Http:JSONEncode(report)})
            if not r.Success then error("HTTP "..r.StatusCode) end
            return Http:JSONDecode(r.Body)
        end)
        if ok then
            lastContact=os.clock()
            if current==nil and c.Mode=="idle" and report.ID==0 and not report.Done and not report.Error then stage("Карта подключена") end
            respond(c)
        elseif current then finish(current,"Потеря связи")
        else stage("Проверьте Helper и HTTP Requests") end
    end
end
