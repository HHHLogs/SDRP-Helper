if not game:GetService("RunService"):IsStudio() then return end
local player=game.Players.LocalPlayer
local event=game.ReplicatedStorage:WaitForChild("RouteHeartbeat")
local input=game:GetService("UserInputService")
local gui=Instance.new("ScreenGui")
gui.Name,gui.ResetOnSpawn,gui.Parent="RouteLabHUD",false,player:WaitForChild("PlayerGui")
local label=Instance.new("TextLabel")
label.Size,label.Position,label.AnchorPoint=UDim2.fromOffset(350,42),UDim2.fromScale(0.5,0.03),Vector2.new(0.5,0)
label.Font,label.TextSize,label.TextColor3=Enum.Font.GothamBold,15,Color3.new(1,1,1)
label.BackgroundColor3,label.BackgroundTransparency=Color3.fromRGB(17,17,22),0.08
label.Text,label.Parent="SD   /   AUTO ROUTE",gui
Instance.new("UICorner",label)
local stroke=Instance.new("UIStroke",label)
stroke.Color,stroke.ApplyStrokeMode=Color3.fromRGB(240,50,70),Enum.ApplyStrokeMode.Border
local focus=true
local panel=Instance.new("Frame")
panel.Size,panel.Position,panel.AnchorPoint=UDim2.fromOffset(284,294),UDim2.fromScale(0.97,0.5),Vector2.new(1,0.5)
panel.BackgroundColor3,panel.BackgroundTransparency=Color3.fromRGB(17,17,22),0.06
panel.Visible,panel.Parent=false,gui
Instance.new("UICorner",panel)
local function line(y,size)
    local t=Instance.new("TextLabel")
    t.Position,t.Size=UDim2.fromOffset(12,y),UDim2.fromOffset(260,30)
    t.BackgroundColor3,t.TextColor3=Color3.fromRGB(38,38,47),Color3.fromRGB(243,244,248)
    t.TextSize,t.Font,t.Parent=size,Enum.Font.GothamBold,panel
    Instance.new("UICorner",t)
    return t
end
local heading=line(10,15)
local rows={}
for n=1,6 do rows[n]=line(12+34*n,14) end
local info=line(252,13)
local shown=0
local function intact()
    if shown==0 then return true end
    if not panel.Visible or panel.Parent~=gui or heading.Parent~=panel or info.Parent~=panel then return false end
    for _,row in ipairs(rows) do if row.Parent~=panel or not row.Visible then return false end end
    return true
end
event.OnClientEvent:Connect(function(serial,s)
    shown=serial
    if serial==0 then panel.Visible=false;return end
    heading.Text="ЗАГРУЗКА    "..s.filled.." / "..s.capacity
    info.Text="Лампы: "..s.bag.."    •    Монеты: "..s.coins
    for n,row in ipairs(rows) do
        local selected=n==s.section and s.bag>0
        row.Text="Отсек "..n.."      "..s.used[n].." / "..s.sizes[n]..(selected and "     ←" or "")
        row.BackgroundColor3=if selected then Color3.fromRGB(194,38,60)
            elseif s.used[n]==s.sizes[n] then Color3.fromRGB(22,108,73) else Color3.fromRGB(38,38,47)
    end
    panel.Visible=true
    game:GetService("RunService").RenderStepped:Wait()
    if shown==serial and focus and intact() and gui.Enabled and label.Visible then
        event:FireServer(true,"shown",serial)
    end
end)

input.WindowFocusReleased:Connect(function() focus=false;event:FireServer(false) end)
input.WindowFocused:Connect(function() focus=true end)
local controls=require(player.PlayerScripts:WaitForChild("PlayerModule")):GetControls()
if event:GetAttribute("Standalone") then
    input.InputBegan:Connect(function(key,processed)
        if focus and not processed and key.KeyCode==Enum.KeyCode.K then event:FireServer(true,"toggle") end
    end)
end
local locked=false
while task.wait(0.32) do
    local valid=focus and intact() and gui.Parent==player.PlayerGui and gui.Enabled and label.Parent==gui and label.Visible
    local moving=valid and player:GetAttribute("AutoMoving")==true
    if moving~=locked then
        if moving then controls:Disable() else controls:Enable() end
        locked=moving
    end
    label.Text=player:GetAttribute("RouteStage") or "SD   /   AUTO ROUTE"
    event:FireServer(valid)
end
