-- Closed single-player logistics yard. All geometry and props are local primitives.
local map = Instance.new("Folder")
map.Name = "RouteLab"
map.Parent = workspace
local C = Color3.fromRGB
local V = Vector3.new
local white, red, charcoal, gold = C(242,243,251), C(235,42,59), C(32,37,51), C(255,181,41)
local function group(name)
    local model = Instance.new("Model")
    model.Name, model.Parent = name, map
    return model
end
local function box(parent, name, pos, size, color, solid, material)
    local p = Instance.new("Part")
    p.Anchored, p.CanCollide = true, solid == true
    p.Name, p.Position, p.Size, p.Color = name, pos, size, color
    p.Material = material or Enum.Material.SmoothPlastic
    p.TopSurface = Enum.SurfaceType.Smooth
    p.BottomSurface = Enum.SurfaceType.Smooth
    p.Parent = parent
    return p
end
local function sign(part, text, color, height)
    local gui = Instance.new("BillboardGui")
    gui.Size, gui.StudsOffset, gui.AlwaysOnTop = UDim2.fromOffset(174,34),V(0,height,0),true
    gui.MaxDistance, gui.Parent = 160,part
    local label=Instance.new("TextLabel")
    label.BackgroundColor3, label.BackgroundTransparency = C(14,15,20),0.1
    label.TextColor3, label.TextSize, label.Font = color,16,Enum.Font.GothamBold
    label.Size, label.Text, label.Parent = UDim2.fromScale(1,1),text,gui
    Instance.new("UICorner",label)
    return label
end
box(map,"Asphalt",V(0,-1,0),V(160,2,100),C(70,76,86),true,Enum.Material.Asphalt)
for _,dir in {-1,1} do
    box(map,"Rail",V(0,1.5,49*dir),V(160,3,2),charcoal,true)
    box(map,"Rail",V(79*dir,1.5,0),V(2,3,100),charcoal,true)
    box(map,"Curb",V(0,3.1,49*dir),V(160,0.2,2),red)
    for x=-68,68,8 do
        box(map,"Lane",V(x,0.02,dir*38),V(4,0.04,0.35),white)
    end
end
for i,data in {{-24,-19,8,32},{0,16,9,37},{26,-13,9,32}} do
    local x,z,w,d=table.unpack(data)
    local m=group("Container "..i)
    box(m,"Block",V(x,4,z),V(w,8,d),i==2 and red or C(44,83,119),true,Enum.Material.Metal)
    for j=-d/2+1,d/2-1,2 do
        box(m,"Rib",V(x,4,z+j),V(w+0.27,7.9,0.3),charcoal)
    end
    for _,side in {-1,1} do
        box(m,"Reflector",V(x,1,z+side*d/2),V(w,0.38,0.18),gold)
    end
end
local cars,npcs={},{}
for i,z in {-21,21} do
    local car=group("Car"..i)
    local body=box(car,"Body",V(-61,2.2,z),V(12,2.3,6.8),i==1 and red or C(63,155,236),true)
    box(car,"Cab",V(-62,4,z),V(5,2.2,6),charcoal,true,Enum.Material.Glass)
    box(car,"Roof",V(-62,5.2,z),V(5.5,0.35,6.4),body.Color)
    for _,side in {-1,1} do
        box(car,"Tail",V(-54.9,2.6,z+side*2.3),V(0.25,0.7,1.6),red,false,Enum.Material.Neon)
        for _,axle in {-65,-57} do
            local wheel=box(car,"Wheel",V(axle,1.5,z+side*3.2),V(1.1,3,3),C(16,16,20),true)
            wheel.Shape=Enum.PartType.Cylinder
            wheel.Orientation=V(0,90,0)
        end
    end
    local locker=Instance.new("Folder")
    locker.Name,locker.Parent="Storage",car
    local slots={}
    for n,size in ipairs({7,1,1,3,1,1}) do
        local section=Instance.new("Folder")
        section.Name,section.Parent="Compartment"..n,locker
        slots[n]={}
        for j=1,size do
            local slot=Instance.new("StringValue")
            slot.Name,slot.Parent="Slot"..j,section
            slots[n][j]=slot
        end
    end
    local pad=box(car,"Loading",V(-51,0.04,z),V(6,0.08,6),body.Color)
    cars[i]={pad=pad,locker=locker,slots=slots,body=body,parked=body.CFrame,label=sign(body,"Авто "..i.."  ·  0/14",white,6)}
    local npc=group("Shop"..i)
    local torso=box(npc,"Torso",V(58,3,z),V(2.2,2.4,1.2),gold,true)
    local head=box(npc,"Head",V(58,5,z),V(1.5,1.5,1.5),C(185,136,94))
    head.Shape=Enum.PartType.Ball
    box(npc,"Cap",V(58,5.7,z),V(2.1,0.45,1.7),charcoal)
    for _,side in {-1,1} do
        box(npc,"Eye",V(57.32,5.05,z+0.3*side),V(0.12,0.18,0.14),charcoal)
        box(npc,"Leg",V(58,1,z+side*0.56),V(1,2,0.95),charcoal)
        box(npc,"Arm",V(58,3,z+side*1.48),V(1,2.2,0.72),gold)
    end
    local counter=box(npc,"Counter",V(54,0.04,z),V(5,0.08,5),gold)
    sign(torso,"Продавец "..i.." · 5 монет",gold,5)
    box(npc,"Desk",V(56.8,1.35,z),V(1,2.7,5),charcoal,true)
    local stock=Instance.new("IntValue")
    stock.Name,stock.Value,stock.Parent="Stock",100,npc
    npcs[i]={pad=counter,body=torso,stock=stock}
    for k=1,3 do
        box(npc,"Lamp",V(56.8,3.14,z+(k-2)*1.5),V(0.8,0.88,0.8),gold,false,Enum.Material.Neon)
    end
end
local spawn=Instance.new("SpawnLocation")
spawn.Size,spawn.Position,spawn.Duration=V(6,1,6),V(-51,0.5,0),0
spawn.Neutral,spawn.Transparency,spawn.Parent=true,0.5,map
return {cars=cars,npcs=npcs,spawn=spawn}
