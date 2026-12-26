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
local menuSerial=0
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
    if job.player.Parent then event:FireClient(job.player,0) end
end
local function finish(job,err)
    if current~=job then return end
    current=nil
    release(job)
    report.Done=err==nil
    report.Error=err
    stage(err or "Машина заполнена")
end
local function ready()
    return actor and actor.Parent and #Players:GetPlayers()==1 and os.clock()-lastUI<1.6 and actor.Character and
        actor.Character:FindFirstChild("HumanoidRootPart") and actor.Character:FindFirstChildOfClass("Humanoid")~=nil
end
event.OnServerEvent:Connect(function(player,ok,action,serial)
    if actor and actor.Parent and actor~=player then return end
    actor=player
    if current and action=="shown" and current.menu==serial then current.shown=serial end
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
    function w.report(text,s,cycles)
        report.Filled,report.Capacity=s.filled,s.capacity
        report.Percent,report.Cycles=math.floor(100*s.filled/s.capacity),cycles
        report.Bag,report.Coins=s.bag,s.coins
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
    local car,seller=Map.cars[c.Car],Map.npcs[c.NPC]
    local player=job.player
    if player:GetAttribute("Coins")==nil then
        player:SetAttribute("Coins",200)
        player:SetAttribute("Lamps",0)
    end
    local function parked()
        return car.body:IsDescendantOf(workspace) and car.pad:IsDescendantOf(workspace)
            and car.body.Anchored and car.body.CFrame==car.parked
    end
    function w.scan()
        if not parked() then error("Машина недоступна",0) end
        local s={used={},sizes={},capacity=0,filled=0,price=5,bag=player:GetAttribute("Lamps"),coins=player:GetAttribute("Coins")}
        for n,slots in ipairs(car.slots) do
            s.used[n],s.sizes[n]=0,#slots
            for i,slot in ipairs(slots) do
                if not slot:IsDescendantOf(car.locker) then error("Отсек недоступен",0) end
                s.capacity+=1
                if slot.Value~="" then
                    s.used[n]+=1
                    s.filled+=1
                elseif not s.section then
                    s.section,s.slot=n,i
                end
            end
        end
        return s
    end
    function w.buy(count)
        local s=w.scan()
        if not w.near(w.npc(c.NPC)) or not seller.body:IsDescendantOf(workspace)
            or not seller.stock.Parent or seller.stock.Value<count or count<1
            or s.bag~=0 or count>s.capacity-s.filled or s.coins<count*s.price then return false end
        seller.stock.Value-=count
        player:SetAttribute("Coins",s.coins-count*s.price)
        player:SetAttribute("Lamps",count)
        return true
    end
    function w.menu(s)
        w.check()
        menuSerial+=1
        job.menu=menuSerial
        event:FireClient(player,job.menu,s)
        local deadline=os.clock()+3
        while job.shown~=job.menu do
            w.check()
            if os.clock()>=deadline then error("Меню загрузки не открылось",0) end
            task.wait(0.04)
        end
    end
    function w.close()
        job.menu=nil
        event:FireClient(player,0)
    end
    function w.load(n,i)
        local s=w.scan()
        if not job.menu or job.menu~=job.shown or not w.near(w.home(c.Car))
            or s.bag<1 or s.section~=n or s.slot~=i then return false end
        local slot=car.slots[n][i]
        if slot.Value~="" then return false end
        slot.Value="Lamp"
        player:SetAttribute("Lamps",s.bag-1)
        car.label.Text="Авто "..c.Car.."  ·  "..(s.filled+1).."/"..s.capacity
        return slot.Value=="Lamp"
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
    if not c.Batch or c.Batch<1 or c.Batch>14 then finish(job,"Обновите Helper и карту");return end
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
        respond({Mode="play",ID=n,Car=1,NPC=1,Delay=400,Limit=300,Batch=3})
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
